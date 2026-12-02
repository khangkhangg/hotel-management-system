import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';

const read = (f: string): Record<string, string> => JSON.parse(readFileSync(join('messages', f), 'utf8'));
const en = read('en.json');
const guestEn = read('guest.en.json');
const drafts = readdirSync('messages').filter((f) => /^guest\.[\w-]+\.json$/.test(f) && f !== 'guest.en.json');
const placeholders = (s: string) => (s.match(/\{\w+\}/g) ?? []).sort().join();

function sources(dir: string): string[] {
	return readdirSync(dir, { withFileTypes: true }).flatMap((e) => {
		const p = join(dir, e.name);
		if (e.isDirectory()) return sources(p);
		return /\.(svelte|ts)$/.test(e.name) && !/\.test\.ts$/.test(e.name) ? [readFileSync(p, 'utf8')] : [];
	});
}
const files = sources('src');
// Staff files import t from i18n.ts. The guest pages define their own t, which calls translate.
const keysIn = (fileList: string[], call: string) =>
	fileList.flatMap((f) => [...f.matchAll(new RegExp(`\\b${call}\\s*'([\\w.-]+)'`, 'g'))].map((m) => m[1])).filter((k) => !k.endsWith('.')); // a key ending in a dot is the start of a built one
const staffKeys = keysIn(files.filter((f) => /import[^;]*\bi18n\.ts/.test(f)), 't\\(');
const guestKeys = keysIn(files.filter((f) => !/import[^;]*\bi18n\.ts/.test(f)), "(?:t\\(|translate\\(\\s*'[\\w-]+',)");

// Staff drafts: a missing key is reported, because English shows instead. A broken {placeholder} fails, because a screen would show raw braces or lose a value.
const staffDrafts = readdirSync('messages').filter((f) => /^staff\.[\w-]+\.json$/.test(f));
const staffGaps = (base: Record<string, string>, d: Record<string, string>) => ({
	missing: Object.keys(base).filter((k) => !(k in d)),
	broken: Object.keys(base).filter((k) => k in d && placeholders(base[k]) !== placeholders(d[k])),
	unknown: Object.keys(d).filter((k) => !(k in base))
});

describe('staff language drafts', () => {
	it('tell a missing key, a broken placeholder and a stray key apart', () => {
		const gaps = staffGaps({ a: 'Hi {name}', b: 'Bye', c: 'Yes' }, { a: 'Hola', b: 'Adios', z: 'x' });
		expect(gaps).toEqual({ missing: ['c'], broken: ['a'], unknown: ['z'] });
	});

	it.each(staffDrafts)('%s keeps every {placeholder} and uses no key English lacks', (f) => {
		const gaps = staffGaps(en, read(f));
		console.info(`${f}: ${gaps.missing.length} of ${Object.keys(en).length} keys missing, English shows for them.`);
		expect(gaps.broken).toEqual([]);
		expect(gaps.unknown).toEqual([]);
	});
});

describe('message files', () => {
	it('has every key that the staff screens ask for', () => {
		expect(staffKeys.length).toBeGreaterThan(100);
		expect([...new Set(staffKeys.filter((k) => !(k in en)))]).toEqual([]);
	});

	it('has every key that the guest screens ask for, in English', () => {
		const known = (k: string) => k in guestEn || `${k}.other` in guestEn;
		expect(guestKeys.length).toBeGreaterThan(20);
		expect([...new Set(guestKeys.filter((k) => !known(k)))]).toEqual([]);
	});

	it.each(drafts)('%s has every English guest key, and only plural forms beyond them', (f) => {
		const d = read(f);
		const base = (k: string) => k.replace(/\.(zero|one|two|few|many|other)$/, '');
		const bases = new Set(Object.keys(guestEn).map(base));
		expect(Object.keys(guestEn).filter((k) => !(k in d) && !(`${base(k)}.other` in d))).toEqual([]);
		expect(Object.keys(d).filter((k) => !bases.has(base(k)))).toEqual([]);
	});

	it.each(drafts)('%s keeps the {placeholders} of the English text', (f) => {
		const d = read(f);
		// A plural form for one thing may leave out the number ("one night"), so only the forms that can hold a count are compared.
		const bad = Object.keys(guestEn).filter((k) => k in d && !/\.(zero|one|two)$/.test(k) && placeholders(guestEn[k]) !== placeholders(d[k]));
		expect(bad).toEqual([]);
	});

	it.each(drafts)('%s has no English text left except the words that are the same in many languages', (f) => {
		const d = read(f);
		// Brand words and words that are the same in the language ("Total", "Confirmation", "Hotel", "Parking", "Photos", "Restaurant").
		const same = new Set(['guest.total', 'guest.step.done', 'manage.chat.hotel', 'guest.photos', 'amenity.parking', 'amenity.restaurant', 'guest.allergen.gluten', 'guest.menu', 'guest.checkinLabel', 'guest.size', 'guest.email']);
		expect(Object.keys(guestEn).filter((k) => d[k] === guestEn[k] && /[A-Za-z]{4}/.test(d[k]) && !same.has(k))).toEqual([]);
	});
});

describe('message files', () => {
	it('no key is written twice in one file, because the last one would silently win', () => {
		for (const f of readdirSync('messages').filter((n) => n.endsWith('.json'))) {
			const keys = [...readFileSync(join('messages', f), 'utf8').matchAll(/^\t"([^"]+)":/gm)].map((m) => m[1]);
			const twice = keys.filter((k, i) => keys.indexOf(k) !== i);
			expect(twice, f).toEqual([]);
		}
	});
});
