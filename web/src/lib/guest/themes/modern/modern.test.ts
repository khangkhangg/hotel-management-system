import { render } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { tick } from 'svelte';
import { afterEach, expect, test, vi } from 'vitest';
import { createBooking } from '../../booking.svelte.ts';
import { dong, full, sparse, type Fixture } from '../fixtures.ts';
import theme from './index.ts';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));
afterEach(() => vi.unstubAllGlobals());

function booking(f: Fixture = full) {
	const b = createBooking(() => f.info, 'a1', { preview: false });
	[b.from, b.to] = ['2026-12-02', '2026-12-03'];
	b.quotes = f.quotes;
	b.searched = true;
	return b;
}

test('the search bar moves to the header after the hero scrolls out', async () => {
	let seen: (entries: { isIntersecting: boolean }[]) => void = () => {};
	vi.stubGlobal(
		'IntersectionObserver',
		class {
			constructor(fn: typeof seen) {
				seen = fn;
			}
			observe() {}
			disconnect() {}
		}
	);
	const { container } = render(theme.Home, { b: booking() });
	const inHeader = () => !!container.querySelector('[data-part="header"] [data-part="search-bar"]');
	expect(inHeader()).toBe(false);
	seen([{ isIntersecting: false }]);
	await tick();
	expect(inHeader()).toBe(true);
	expect(container.querySelectorAll('[data-part="search-bar"]')).toHaveLength(1);
	seen([{ isIntersecting: true }]);
	await tick();
	expect(inHeader()).toBe(false);
});

test('room halves alternate sides', () => {
	const { container } = render(theme.Home, { b: booking() });
	expect([...container.querySelectorAll('[data-part="room"]')].map((r) => r.getAttribute('data-side'))).toEqual(['start', 'end']);
});

test('phone search is 1 button that opens full screen', async () => {
	vi.stubGlobal('matchMedia', (media: string) => ({ media, matches: true, addEventListener() {}, removeEventListener() {} }));
	const { container } = render(theme.Home, { b: booking() });
	const bar = container.querySelector('[data-part="search-bar"]')!;
	expect(bar.querySelectorAll('button')).toHaveLength(1);
	expect(container.querySelector('dialog.full')).toBeNull();
	await userEvent.click(bar.querySelector('button')!);
	const dialog = container.querySelector('dialog.full')!;
	expect(dialog.querySelector('[data-part="calendar"]')).not.toBeNull();
	expect(dialog.querySelectorAll('[data-part="stepper"]')).toHaveLength(3);
});

test('a price over 9 characters steps down a size', () => {
	const { container } = render(theme.Home, { b: booking(dong) });
	expect([...container.querySelectorAll('.price')].map((p) => p.classList.contains('long'))).toEqual([true, true]);
	const usd = render(theme.Home, { b: booking() });
	expect(usd.container.querySelector('.price.long')).toBeNull();
});

test('a room with no photo has no photo block, only its text', () => {
	const { container } = render(theme.Home, { b: booking(sparse) });
	const rooms = [...container.querySelectorAll('[data-part="room"]')];
	expect(rooms.length).toBeGreaterThan(0);
	for (const r of rooms) expect(r.querySelector('.photo')).toBeNull();
});

test('each room card folds its rates and keeps the rows in the page', () => {
	const { container } = render(theme.Home, { b: booking() });
	const rooms = container.querySelectorAll('[data-part="room"]');
	expect(container.querySelectorAll('[data-part="room"] details[data-part="rates-fold"]')).toHaveLength(rooms.length);
	expect(container.querySelectorAll('[data-part="room"] [data-part="rate"]').length).toBeGreaterThan(0);
});

test('the home shows at most two reviews', () => {
	const { container } = render(theme.Home, { b: booking() });
	expect(container.querySelectorAll('.said li').length).toBeLessThanOrEqual(2);
});
