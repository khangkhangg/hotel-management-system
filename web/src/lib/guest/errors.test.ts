import { readdirSync, readFileSync } from 'node:fs';
import { expect, test } from 'vitest';
import { errorText } from './errors.ts';

const langs = ['ar', 'bn', 'en', 'es', 'fr', 'hi', 'pt', 'ru', 'ur', 'vi', 'zh-Hans'];

// A code the server can send for a guest, with no message, shows as a raw key ("guest.error.internal").
test('every code the guest booking answers with has a message in all 11 guest files', () => {
	const go = readFileSync('../api/internal/guestbooking/guestbooking.go', 'utf8');
	const body = go.slice(go.indexOf('func bookingError'), go.indexOf('// quote prices a stay'));
	const codes = [...body.matchAll(/httpx\.Error\(w, [^,]+, "([a-z_]+)"/g)].map((m) => m[1]);
	expect(codes.length).toBeGreaterThan(10);
	const missing = langs.flatMap((l) => {
		const file = JSON.parse(readFileSync(`messages/guest.${l}.json`, 'utf8'));
		return codes.filter((c) => !file[`guest.error.${c}`]).map((c) => `${l}:${c}`);
	});
	expect(missing).toEqual([]);
});

test('a code with no message shows the generic text, never the key', () => {
	const t = (k: string) => (k === 'guest.error.generic' ? 'Something went wrong.' : k);
	expect(errorText(t, 'internal')).toBe('Something went wrong.');
	expect(errorText((k) => (k === 'guest.error.sold_out' ? 'Gone.' : k), 'sold_out')).toBe('Gone.');
});

test('guest screens build error text through errorText only', () => {
	const files = (readdirSync('src/lib/guest', { recursive: true }) as string[]).filter((f) => /\.(svelte|ts)$/.test(f) && !f.endsWith('.test.ts') && f !== 'errors.ts');
	const raw = files.filter((f) => /guest\.error\.\$\{/.test(readFileSync(`src/lib/guest/${f}`, 'utf8')));
	expect(raw).toEqual([]);
});

test('the not-found and outage pages have words in all 11 guest files', () => {
	const keys = ['guest.notFound.title', 'guest.notFound.body', 'guest.notFound.action', 'guest.outage.title', 'guest.outage.body', 'guest.outage.retry'];
	const missing = langs.flatMap((l) => {
		const file = JSON.parse(readFileSync(`messages/guest.${l}.json`, 'utf8'));
		return keys.filter((k) => !file[k]).map((k) => `${l}:${k}`);
	});
	expect(missing).toEqual([]);
});
