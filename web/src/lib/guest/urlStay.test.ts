import { expect, test } from 'vitest';
import { linkDatesRefused, stayFromUrl } from './urlStay.ts';

const q = (s: string) => new URLSearchParams(s);

test('a link with checkin, checkout and guests fills the search', () => {
	expect(stayFromUrl(q('checkin=2026-12-20&checkout=2026-12-23&guests=3'), '2026-12-03')).toEqual({ from: '2026-12-20', to: '2026-12-23', adults: 3 });
});

test('dates without guests leave the guests alone', () => {
	expect(stayFromUrl(q('checkin=2026-12-20&checkout=2026-12-21'), '2026-12-03')).toEqual({ from: '2026-12-20', to: '2026-12-21' });
});

test('bad, past or reversed dates are ignored', () => {
	expect(stayFromUrl(q('checkin=soon&checkout=later'), '2026-12-03')).toBeNull();
	expect(stayFromUrl(q('checkin=2026-12-01&checkout=2026-12-05'), '2026-12-03')).toBeNull();
	expect(stayFromUrl(q('checkin=2026-12-20&checkout=2026-12-20'), '2026-12-03')).toBeNull();
});

test('a link whose dates were refused is told apart from a link without dates', () => {
	expect(linkDatesRefused(q('checkin=2026-12-01&checkout=2026-12-05'), '2026-12-03')).toBe(true);
	expect(linkDatesRefused(q('checkin=2026-12-20&checkout=2026-12-20'), '2026-12-03')).toBe(true);
	expect(linkDatesRefused(q('checkin=2026-12-25&checkout=2026-12-20'), '2026-12-03')).toBe(true);
	expect(linkDatesRefused(q('guests=3'), '2026-12-03')).toBe(false);
	expect(linkDatesRefused(q('checkin=2026-12-20&checkout=2026-12-23'), '2026-12-03')).toBe(false);
});

test('guests outside 1 to 20 are ignored', () => {
	expect(stayFromUrl(q('checkin=2026-12-20&checkout=2026-12-22&guests=0'), '2026-12-03')).toEqual({ from: '2026-12-20', to: '2026-12-22' });
});
