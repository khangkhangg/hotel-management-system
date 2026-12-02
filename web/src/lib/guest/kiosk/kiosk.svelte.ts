// The state and actions of the check-in tablet. Everything lives in memory only: the tablet is shared, so
// nothing a guest types may reach localStorage, sessionStorage or IndexedDB (spec: self check-in plan, C1).
import { direction, translate } from '../locale.ts';
import { missingField, registrationBody, type Registration, type RegistrationForm } from '#lib/registration/registration.ts';

export type Screen = 'boot' | 'pair' | 'off' | 'offline' | 'welcome' | 'find' | 'confirm' | 'guests' | 'sign' | 'pay' | 'done' | 'help';

export type Visit = {
	state: 'ok' | 'too_early' | 'cancelled' | 'already_in';
	session?: string;
	firstName?: string;
	arrival?: string;
	departure?: string;
	roomType?: string;
	adults?: number;
	children?: number;
	done?: { firstName: string }[];
	form?: RegistrationForm;
	rules?: string;
	signed?: boolean;
	due?: { amount: number; currency: string } | null;
};

export type Done = { firstName: string; room: string | null; keyText: string; wifiName: string; wifiPassword: string; breakfast: string };

/** What a failed request tells the screen: the status and the error code the server gave. */
export type Failure = { status: number; code: string };

type Deps = { fetch?: typeof fetch; reset?: () => void; retryMs?: number };

const steps: Record<string, number> = { welcome: 1, find: 2, confirm: 3, guests: 4, sign: 5, pay: 6, done: 7, help: 0 };
const back: Partial<Record<Screen, Screen>> = { find: 'welcome', confirm: 'find', guests: 'confirm', sign: 'guests', pay: 'sign' };

export function createKiosk(slug: string, deps: Deps = {}) {
	const doFetch = deps.fetch ?? ((...a: Parameters<typeof fetch>) => fetch(...a));
	const base = `/api/public/${encodeURIComponent(slug)}/kiosk`;
	let csrf = '';

	let screen = $state<Screen>('boot');
	let before = $state<Screen>('welcome'); // where "Back to my check-in" goes after Get help
	let locale = $state('en');
	let visit = $state<Visit | null>(null);
	let session = '';
	let finished = $state<Done | null>(null);
	let message = $state(''); // a key of guest.kiosk.*, shown on the screen that asked
	let lost = $state(false); // the connection dropped while the form was open; the form is kept
	let busy = $state(false);
	let paper = $state(false);
	let retry: ReturnType<typeof setTimeout> | undefined;

	/** Text for a guest.kiosk key in the language the guest picked. */
	const t = (key: string, params: Record<string, string | number> = {}) => translate(locale, key, params);

	async function call<T = unknown>(method: string, path: string, body?: unknown): Promise<{ ok: boolean; status: number; code: string; data: T }> {
		const headers: Record<string, string> = { Accept: 'application/json' };
		if (method !== 'GET') {
			csrf ||= ((await (await doFetch('/api/csrf', { credentials: 'same-origin' })).json()) as { token: string }).token;
			headers['X-CSRF-Token'] = csrf;
		}
		if (body !== undefined) headers['Content-Type'] = 'application/json';
		if (session) headers['X-Kiosk-Session'] = session;
		const res = await doFetch(base + path, { method, headers, credentials: 'same-origin', body: body === undefined ? undefined : JSON.stringify(body) });
		const text = await res.text();
		const data = (text ? JSON.parse(text) : undefined) as T;
		return { ok: res.ok, status: res.status, code: (data as { error?: { code?: string } } | undefined)?.error?.code ?? '', data };
	}

	/** Like call, but a dropped connection keeps the form and offers a retry instead of throwing. */
	async function safely<T>(method: string, path: string, body?: unknown) {
		busy = true;
		lost = false;
		try {
			const r = await call<T>(method, path, body);
			if (r.code === 'session_over') {
				message = 'guest.kiosk.sessionOver';
				await reset();
			} else if (r.code === 'unpaired' || r.code === 'off') await boot();
			return r;
		} catch {
			lost = true;
			return null;
		} finally {
			busy = false;
		}
	}

	async function boot() {
		clearTimeout(retry);
		try {
			const r = await call<{ state: string }>('GET', '/status');
			screen = r.data.state === 'ready' ? 'welcome' : r.data.state === 'off' ? 'off' : 'pair';
		} catch {
			screen = 'offline';
			retry = setTimeout(boot, deps.retryMs ?? 10_000);
		}
	}

	async function pair(code: string): Promise<'ok' | 'bad' | 'slow'> {
		const r = await safely('POST', '/pair', { code });
		if (r?.ok) {
			await boot();
			return 'ok';
		}
		return r?.status === 429 ? 'slow' : 'bad';
	}

	const go = (s: Screen) => {
		message = '';
		lost = false;
		screen = s;
	};

	function start() {
		go('find');
	}

	async function find(code: string, lastName: string) {
		message = '';
		const r = await safely<Visit & { error?: unknown }>('POST', '/find', { code, lastName });
		if (!r) return;
		if (r.status === 404) message = 'guest.kiosk.find.noMatch';
		else if (r.status === 429) message = 'guest.kiosk.find.slowDown';
		else if (r.ok) {
			visit = r.data;
			session = r.data.session ?? '';
			if (r.data.state === 'ok') go('confirm');
			else message = r.data.state === 'too_early' ? 'guest.kiosk.state.tooEarly' : r.data.state === 'cancelled' ? 'guest.kiosk.state.cancelled' : 'guest.kiosk.state.alreadyIn';
		} else message = 'guest.kiosk.error';
	}

	async function saveGuest(value: Registration, form: RegistrationForm | undefined): Promise<string> {
		const missing = missingField(value, form);
		if (missing) return `missing:${missing}`;
		const r = await safely<Visit>('PUT', '/people', registrationBody(value));
		if (!r) return 'lost';
		if (r.ok) {
			visit = r.data;
			return '';
		}
		return r.code === 'missing_field' ? 'missing:' : r.code || 'error';
	}

	async function finish(withPaper: boolean) {
		paper = withPaper;
		const r = await safely<Done>('POST', '/finish', { paper: withPaper });
		if (!r) return;
		if (r.ok) {
			finished = r.data;
			go('done');
		} else message = r.code === 'guests_missing' ? 'guest.kiosk.guests.missing' : 'guest.kiosk.error';
	}

	async function sign(signature: string) {
		const r = await safely('POST', '/sign', { signature, locale });
		if (!r) return;
		if (r.ok) await afterSign(false);
		else message = r.code === 'guests_missing' ? 'guest.kiosk.guests.missing' : 'guest.kiosk.error';
	}

	/** The guest signs on paper at the desk, or has signed: pay comes next when something is due. */
	async function afterSign(onPaper: boolean) {
		paper = onPaper;
		if (visit?.due) go('pay');
		else await finish(onPaper);
	}

	async function help() {
		if (screen !== 'help') before = screen;
		await safely('POST', '/help');
		go('help');
	}

	/** Forgets everything: ends the session, then loads the page again so memory is cleared. */
	async function reset() {
		try {
			await call('POST', '/end');
		} catch {
			// offline: the session ends by itself after 15 minutes
		}
		session = '';
		visit = null;
		finished = null;
		screen = 'welcome';
		(deps.reset ?? (() => location.replace(location.pathname)))();
	}

	return {
		get screen() { return screen; },
		get locale() { return locale; },
		set locale(code: string) { locale = code; },
		get dir() { return direction(locale); },
		get visit() { return visit; },
		get finished() { return finished; },
		get message() { return message; },
		get lost() { return lost; },
		get busy() { return busy; },
		get paper() { return paper; },
		get step() { return steps[screen === 'help' ? before : screen] ?? 0; },
		get canGoBack() { return screen in back; },
		get showsHelp() { return !['boot', 'pair', 'off', 'offline', 'help'].includes(screen); },
		get previous() { return before; },
		t,
		boot,
		pair,
		start,
		find,
		saveGuest,
		sign,
		afterSign,
		finish,
		help,
		reset,
		goBack: () => go(back[screen] ?? 'welcome'),
		toSign: () => go('sign'),
		unhelp: () => go(before),
		go
	};
}

export type Kiosk = ReturnType<typeof createKiosk>;
