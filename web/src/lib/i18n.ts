import en from '../../messages/en.json' with { type: 'json' };

type Words = Record<string, string>;
const messages: Words = en;

// A language is offered only once its draft file messages/staff.<code>.json exists.
// Only English ships in the first load; the others are fetched when the chosen language needs them.
// Plain Node (the Playwright specs read nav.ts) has no import.meta.glob: there only English is offered.
let files: Record<string, () => Promise<Words>> = {};
try {
	files = import.meta.glob<Words>('../../messages/staff.*.json', { import: 'default' });
} catch {
	/* no glob */
}
const fileFor = (code: string) => Object.entries(files).find(([path]) => path.endsWith(`/staff.${code}.json`))?.[1];

export const dictionaries: Record<string, Words> = { en };

/** Fetches a language's words so t() stays synchronous once it resolves. */
export async function loadLocale(code: string) {
	const load = fileFor(code);
	if (load && !dictionaries[code]) dictionaries[code] = await load();
}

/** `reviewed: false` means a machine draft that no native speaker has checked yet. */
export const locales: { code: string; name: string; reviewed: boolean }[] = [
	{ code: 'en', name: 'English', reviewed: true },
	{ code: 'vi', name: 'Tiếng Việt', reviewed: false },
	{ code: 'es', name: 'Español', reviewed: false },
	{ code: 'zh-Hans', name: '简体中文', reviewed: false },
	{ code: 'pt', name: 'Português', reviewed: false }
];
export const offered = () => locales.filter((l) => l.code in dictionaries || fileFor(l.code));
export const pickLocale = (code: string | null | undefined) => (offered().some((l) => l.code === code) ? code! : 'en');

const KEY = 'staffLocale';
/** The language of the staff screens. */
export let locale = 'en';

export function applyLocale(code: string | null | undefined) {
	// no saved choice: the first language the browser asks for that we have
	const browser = typeof navigator === 'undefined' ? undefined : navigator.languages?.map((l) => l.split('-')[0]).find((l) => offered().some((o) => o.code === l));
	locale = pickLocale(code ?? browser);
	if (typeof document !== 'undefined') document.documentElement.lang = locale;
}

/** Saves the choice for this browser and reloads, because every `t()` call is already drawn. shortcut: per browser not per account, reload not live switch; replace if staff share one PC or switch often. */
export function setLocale(code: string) {
	try {
		localStorage.setItem(KEY, code);
	} catch {
		/* storage blocked: the choice lasts until the page closes */
	}
	applyLocale(code);
	location.reload();
}

try {
	applyLocale(typeof localStorage === 'undefined' ? null : localStorage.getItem(KEY));
} catch {
	applyLocale(null);
}
// shortcut: top-level await holds the first render for a non-English user until the file arrives; replace if a flash of English is preferred.
await loadLocale(locale);

/** The language saved on the account wins over this browser: switch to it once after sign-in. */
export function adoptLocale(code: string | null | undefined) {
	if (code && offered().some((l) => l.code === code) && code !== locale) setLocale(code);
}

/** True when the key has a message. */
export const has = (key: string) => key in messages;

/** The text for a key in a language, with {placeholders} filled. A key missing there falls back to English, and one missing everywhere shows itself, so a gap is easy to spot. */
export function translate(code: string, key: string, params: Record<string, string | number> = {}): string {
	const text = dictionaries[code]?.[key] ?? messages[key];
	if (text === undefined) return key;
	return text.replace(/\{(\w+)\}/g, (whole, name) => (name in params ? String(params[name]) : whole));
}

/** A status word from the API ("out_of_order") in the chosen language. A word with no `status.` key shows capitalised. */
export function status(word: string): string {
	if (has(`status.${word}`)) return t(`status.${word}`);
	const w = word.replace('_', ' ');
	return w.charAt(0).toLocaleUpperCase('en') + w.slice(1);
}

/** The text for a key in the chosen language. */
export const t = (key: string, params: Record<string, string | number> = {}): string => translate(locale, key, params);
