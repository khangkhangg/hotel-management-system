import en from '../../messages/en.json' with { type: 'json' };

type Words = Record<string, string>;
const messages: Words = en;

// A language is offered only once its draft file messages/staff.<code>.json exists.
// Plain Node (the Playwright specs read nav.ts) has no import.meta.glob: there only English is offered.
let files: Record<string, Words> = {};
try {
	files = import.meta.glob<Words>('../../messages/staff.*.json', { eager: true, import: 'default' });
} catch {
	/* no glob */
}
export const dictionaries: Record<string, Words> = { en };
for (const [path, words] of Object.entries(files)) dictionaries[path.match(/staff\.([\w-]+)\.json$/)![1]] = words;

/** `reviewed: false` means a machine draft that no native speaker has checked yet. */
export const locales: { code: string; name: string; reviewed: boolean }[] = [
	{ code: 'en', name: 'English', reviewed: true },
	{ code: 'vi', name: 'Tiếng Việt', reviewed: false },
	{ code: 'es', name: 'Español', reviewed: false },
	{ code: 'zh-Hans', name: '简体中文', reviewed: false },
	{ code: 'pt', name: 'Português', reviewed: false }
];
export const offered = () => locales.filter((l) => l.code in dictionaries);
export const pickLocale = (code: string | null | undefined) => (offered().some((l) => l.code === code) ? code! : 'en');

const KEY = 'staffLocale';
/** The language of the staff screens. */
export let locale = 'en';

export function applyLocale(code: string | null | undefined) {
	locale = pickLocale(code);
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
