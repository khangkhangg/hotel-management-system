import { readFileSync, readdirSync } from 'node:fs';
import { render } from '@testing-library/svelte';
import { afterEach, expect, test, vi } from 'vitest';
import { createBooking } from '../booking.svelte.ts';
import { full } from './fixtures.ts';
import theme from './modern/index.ts';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));
afterEach(() => vi.unstubAllGlobals());

const read = (p: string) => readFileSync(new URL(p, import.meta.url), 'utf8');
const css = { modern: read('./modern/theme.css'), classic: read('./classic/theme.css') };
const block = (src: string, selector: string) => src.split('}').find((b) => b.includes(selector)) ?? '';

for (const name of ['modern', 'classic'] as const) {
	test(`${name}: the language select shows its whole word and the bottom lines up with the page`, () => {
		expect(block(css[name], "[data-part='header'] select")).toMatch(/padding-inline:\s*4px/);
		expect(css[name]).toMatch(/--bottom-pad:/);
		expect(css[name]).toMatch(/--bottom-heading:/);
		expect(css[name]).toMatch(/\[data-part='bottom'\] \.visit/);
	});
}

test('modern: the name is 18/25 on every page, the same as the Home header', () => {
	expect(css.modern).toMatch(/\[data-part='header'\] h1 \{\s*font: 600 18px \/ 25px/);
	expect(css.modern).not.toMatch(/\[data-part='header'\] h1 \{\s*font-size: 28px/);
});

test('modern: a 320 px page uses 16 px of padding', () => {
	expect(css.modern).toMatch(/max-width: 359px\)[^}]*\{\s*:root\[data-theme='modern'\] \{\s*--modern-pad: 16px/);
});

test('the bottom block reads the theme padding', () => {
	expect(read('../parts/about/AboutBottom.svelte')).toMatch(/var\(--bottom-pad\)/);
});

test('a long hotel name gets its own row at phone width', () => {
	const mk = (name: string) => render(theme.Home, { b: createBooking(() => ({ ...full.info, name }), 'a1', { preview: false }) }).container;
	expect(mk('Khách sạn Sông Hàn Riverside Đà Nẵng Grand Palace').querySelector('[data-part="header"]')).toHaveClass('long');
	expect(mk('Hotel Riverside').querySelector('[data-part="header"]')).not.toHaveClass('long');
	for (const n of ['modern', 'classic'] as const) expect(css[n]).toMatch(/\[data-part='header'\]\.long/);
});

test('every guest language has the check-in state "pending"', () => {
	const dir = 'messages/';
	const files = readdirSync(dir).filter((f) => /^guest\.[\w-]+\.json$/.test(f));
	expect(files.length).toBeGreaterThanOrEqual(11);
	for (const f of files) expect(JSON.parse(readFileSync(dir + f, 'utf8')), f).toHaveProperty(['manage.checkin.state.pending']);
});

test('modern keeps the check-in button row as a row, and classic gives the countdown no dotted leader', () => {
	expect(css.modern).not.toMatch(/> :is\(\.row, div:has/);
	expect(css.classic).toMatch(/p:not\(\[data-part='countdown'\]\):has/);
});

test('modern shows whole chips in one row instead of a scroll row', () => {
	expect(read('./modern/RoomBand.svelte')).not.toMatch(/overflow-x:\s*auto/);
});

test('classic centres the seller footer', () => {
	expect(css.classic).toMatch(/\[data-part='legal'\] \{\s*justify-content: center/);
});

test('modern keeps a price on one line', () => {
	expect(block(read('./modern/RoomBand.svelte'), '.price {')).toMatch(/white-space: nowrap/);
});
