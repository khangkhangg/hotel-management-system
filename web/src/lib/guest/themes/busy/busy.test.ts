import { fireEvent, render } from '@testing-library/svelte';
import { describe, expect, test, vi } from 'vitest';
import { readFileSync } from 'node:fs';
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

test('the page reads mosaic, title row, book bar, tab strip, in that order, with the one h1 in the title row', () => {
	const el = draw(full);
	const order = ['.mosaic', '.title', '[data-part="book-bar"]', '[data-part="contents"]', '#rooms'].map((s) => el.querySelector(s)!);
	for (let i = 1; i < order.length; i++) expect(order[i - 1].compareDocumentPosition(order[i]) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	expect(el.querySelectorAll('h1')).toHaveLength(1);
	expect(el.querySelector('.title h1')).not.toBeNull();
});

test('the tab for the section being read is marked with aria-current location', async () => {
	const el = draw(full);
	await fireEvent.scroll(window);
	expect(el.querySelectorAll('[data-part="contents"] [aria-current="location"]')).toHaveLength(1);
});

test('a room row has a thumb button when it has photos, and a plain tinted square (no img, no button) when not', () => {
	const rooms = [...draw(full).querySelectorAll('[data-part="rooms"] > li')];
	for (const li of rooms) {
		const photos = li.querySelectorAll('[data-part="room-photos"] img').length;
		expect(li.querySelectorAll('button.thumb')).toHaveLength(photos ? 1 : 0);
		if (!photos) expect(li.querySelector('.thumb-empty svg')).not.toBeNull();
	}
	expect(rooms.some((li) => li.querySelector('button.thumb'))).toBe(true);
});

const withSite = (site: Partial<Fixture['info']['site']>): Fixture => ({ ...full, info: { ...full.info, site: { ...full.info.site, ...site } } });
const photoOf = (id: string) => ({ ...full.info.site.photos[1], id });

test('more than 8 amenities show 8 chips and a +N button that shows the rest', async () => {
	const names = Array.from({ length: 11 }, (_, i) => `wifi${i}`);
	const el = draw(withSite({ amenities: names }));
	const chips = () => [...el.querySelectorAll('[data-part="amenity-chips"] li')];
	expect(chips()).toHaveLength(8);
	const more = el.querySelector<HTMLButtonElement>('[data-part="amenities-more"]')!;
	expect(more.textContent).toContain('+3');
	await fireEvent.click(more);
	expect(chips()).toHaveLength(11);
});

test.each([
	[0, 0, 'n0'],
	[1, 1, 'n1'],
	[2, 2, 'n2'],
	[5, 5, 'n3']
])('a hotel with %i photos draws a mosaic with %i buttons (%s)', (count, buttons, cls) => {
	const cover = { ...full.info.site.photos[0], id: 'c0' };
	const photos = Array.from({ length: count }, (_, i) => (i === 0 ? cover : photoOf(`p${i}`)));
	const m = draw(withSite({ photos })).querySelector('.mosaic')!;
	expect(m.querySelectorAll('button')).toHaveLength(buttons);
	expect(m.classList.contains(cls)).toBe(true);
});

test('the book bar and the facts sit in a side column that is sticky on desktop', () => {
	const side = draw(full).querySelector('aside.side')!;
	expect(side.querySelector('[data-part="book-bar"]')).not.toBeNull();
	expect(side.querySelector('dl')).not.toBeNull();
});

test('every sticky bar of the theme turns static on a landscape phone', () => {
	const css = readFileSync('src/lib/guest/themes/busy/theme.css', 'utf8');
	expect(css).toMatch(/max-height:\s*500px[\s\S]*confirm-bar[\s\S]*position:\s*static/);
});

test('the details summary is a bordered card with a lagoon strip, and the confirmation has a lagoon strip and a bordered code box', () => {
	const css = readFileSync('src/lib/guest/themes/busy/theme.css', 'utf8');
	expect(css).toMatch(/\[data-part='summary'\] > h2,[\s\S]*?summary\.folded[\s\S]*?background:\s*var\(--busy-lagoon\)/);
	expect(css).toMatch(/\[data-part='code'\][\s\S]*?border:\s*1px solid/);

});

	test('review fixes: 44px +N chip, 52px accordion rows, three photos fill the mosaic, a space before the tax note, 1160 at 1280', () => {
		const css = readFileSync('src/lib/guest/themes/busy/theme.css', 'utf8');
		const home = readFileSync('src/lib/guest/themes/busy/Home.svelte', 'utf8');
		expect(css).toMatch(/amenities-more[\s\S]*?min-inline-size:\s*44px/);
		expect(css).toMatch(/details\.fold > summary[\s\S]*?min-block-size:\s*52px/);
		expect(css).toMatch(/\.page > :is\(button, a\)[\s\S]*?margin-inline:\s*16px/);
		expect(home).toMatch(/\.n3 \.m2/);
		expect(home).toMatch(/\}\s\{b\.t\('guest\.withTaxes'\)/);
		expect(home).toMatch(/min-width: 1280px[\s\S]*?1160px/);
	});
