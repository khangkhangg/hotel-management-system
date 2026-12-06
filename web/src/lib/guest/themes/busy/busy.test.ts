import { fireEvent, render } from '@testing-library/svelte';
import { describe, expect, test, vi } from 'vitest';
import { createBooking } from '../../booking.svelte.ts';
import { full, sparse, type Fixture } from '../fixtures.ts';
import Home from './Home.svelte';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));

function booking(f: Fixture, searched = true) {
	const b = createBooking(() => f.info, 'a1', { preview: false });
	[b.from, b.to] = ['2026-12-02', '2026-12-03'];
	if (searched) [b.quotes, b.searched] = [f.quotes, true];
	return b;
}
const draw = (f: Fixture, searched = true) => render(Home, { b: booking(f, searched) }).container;
const contents = (el: Element) =>
	[...el.querySelectorAll('[data-part="contents"] a')].map((a) => [...a.querySelectorAll('span')].map((s) => s.textContent?.trim()).filter(Boolean).join(' '));

describe('busy', () => {
	test('the contents list shows only sections with content, with real counts', () => {
		expect(contents(draw(full))).toEqual(['Rooms 2', 'Photos 1', 'Amenities 3', 'Guest reviews 3', 'Policies 4']);
		expect(contents(draw(sparse))).toEqual(['Rooms 2', 'Policies 3']);
	});

	test('offers start open', () => {
		const offers = [...draw(full).querySelectorAll<HTMLDetailsElement>('details[data-part="offers"]')];
		expect(offers.length).toBeGreaterThan(0);
		expect(offers.every((d) => d.open)).toBe(true);
	});

	test.each([['full', full, true], ['sparse', sparse, true], ['unsearched', full, false]] as const)('the bottom bar is present with %s content', (_, f, searched) => {
		expect(draw(f, searched).querySelector('[data-part="book-bar"]')).not.toBeNull();
	});

	test('the calendar opens upward, with every search field', async () => {
		const el = draw(full);
		expect(el.querySelector('[data-sheet="stay"]')).toBeNull();
		await fireEvent.click(el.querySelector('[data-part="date-open"]')!);
		const sheet = el.querySelector('[data-sheet="stay"][data-opens="up"]')!;
		expect(sheet.querySelectorAll('[data-part="calendar"] [role="group"]:not([data-part="stepper"])')).toHaveLength(2);
		for (const label of ['Adults', 'Children', 'Rooms', 'Promo code (optional)']) expect(sheet.textContent).toContain(label);
	});
});

// Ruling 4: Busy headings use its sans, so Busy stays apart from Classic (Spectral).
test.each(['theme.css', 'Home.svelte', 'Room.svelte', 'Crest.svelte', 'kiosk.css'])('busy %s uses no serif face', async (file) => {
	const { readFileSync } = await import('node:fs');
	const src = readFileSync(`src/lib/guest/themes/busy/${file}`, 'utf8');
	expect(src).not.toMatch(/spectral|(?<!sans-)serif/i);
});
