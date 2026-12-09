import { has, t } from './i18n.ts';
import { toasts } from './ui/toast.svelte.ts';

export class ApiError extends Error {
	constructor(
		public status: number,
		public code: string,
		message: string,
		/** Seconds to wait, when the server sent Retry-After. */
		public retryAfter?: number,
		/** What the server added to the error, such as who changed the row first. */
		public detail: Record<string, unknown> = {}
	) {
		super(message);
	}
}

let csrf: string | null = null;
let property: string | null = null;
let unauthorized: ((path: string) => void) | null = null;

/** Called with the path of any request that finds the session gone (401), except sign-in itself. */
export function onUnauthorized(handler: ((path: string) => void) | null) {
	unauthorized = handler;
}

/** Forget the cached CSRF token and property. For tests and for signing out. */
export function resetApi() {
	csrf = null;
	property = null;
}

/** The property the next requests are about, sent as X-Property-Id. */
export function setProperty(id: string | null) {
	property = id;
}

async function csrfToken(): Promise<string> {
	if (!csrf) {
		const res = await fetch('/api/csrf', { credentials: 'same-origin' });
		csrf = ((await res.json()) as { token: string }).token;
	}
	return csrf;
}

async function request<T>(method: string, path: string, body?: unknown, retried = false, key?: string, onHeaders?: (h: Headers) => void): Promise<T> {
	const headers: Record<string, string> = { Accept: 'application/json' };
	if (method !== 'GET') {
		headers['X-CSRF-Token'] = await csrfToken();
		if (body !== undefined) headers['Content-Type'] = body instanceof Blob ? body.type : 'application/json';
	}
	if (property) headers['X-Property-Id'] = property;
	if (key) headers['Idempotency-Key'] = key;
	const res = await fetch(path, {
		method,
		headers,
		credentials: 'same-origin',
		body: body === undefined ? undefined : body instanceof Blob ? body : JSON.stringify(body)
	});
	if (res.ok) {
		// the shell reads its menu counts again after any write
		if (method !== 'GET' && typeof window !== 'undefined') window.dispatchEvent(new Event('app:changed'));
		onHeaders?.(res.headers);
		if (res.headers.get('Content-Type')?.startsWith('text/csv')) return (await res.text()) as T;
		if (res.headers.get('Content-Type')?.startsWith('image/')) return (await res.blob()) as T; // a photo comes back as a file // an export is a file, not JSON
		const text = await res.text(); // a 201 may carry no body, like a 204
		return (text ? JSON.parse(text) : undefined) as T;
	}

	const data = (await res.json().catch(() => null)) as { error?: { code?: string; message?: string } & Record<string, unknown> } | null;
	const code = data?.error?.code ?? 'error';
	if (code === 'csrf' && !retried) {
		csrf = null; // the cookie was renewed or lost; fetch a fresh token and try once more
		return request<T>(method, path, body, true, key, onHeaders);
	}
	if (res.status === 401 && !path.startsWith('/api/sign-in')) unauthorized?.(path);
	throw new ApiError(res.status, code, data?.error?.message ?? res.statusText, Number(res.headers.get('Retry-After')) || undefined, data?.error);
}

export const api = {
	/** A page of a list with the total the server counted (X-Total-Count). */
	list: async <T>(path: string) => {
		let total = 0;
		const items = await request<T[]>('GET', path, undefined, false, undefined, (h) => (total = Number(h.get('X-Total-Count')) || 0));
		return { items, total };
	},
	get: <T>(path: string) => request<T>('GET', path),
	post: <T>(path: string, body?: unknown, key?: string) => request<T>('POST', path, body ?? {}, false, key),
	put: <T>(path: string, body?: unknown, key?: string) => request<T>('PUT', path, body ?? {}, false, key),
	patch: <T>(path: string, body?: unknown, key?: string) => request<T>('PATCH', path, body ?? {}, false, key),
	delete: <T>(path: string) => request<T>('DELETE', path)
};

/** Words for an error: the screen's own copy for a known code, else the server's message. */
export function errorText(e: unknown): string {
	if (e instanceof ApiError) {
		const text = has(`error.${e.code}`) ? t(`error.${e.code}`) : e.message;
		// The demo limit is a message at the top of the page, far from the pressed button, so it is also a toast.
		if (e.code === 'demo_limit') toasts.show(text);
		return text;
	}
	return t(e instanceof TypeError ? 'error.network' : 'error.unknown');
}
