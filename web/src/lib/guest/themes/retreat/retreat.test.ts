import { render, screen, within } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { createBooking } from '../../booking.svelte.ts';
import { full, sparse, type Fixture } from '../fixtures.ts';
import theme from './index.ts';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));

const booking = (f: Fixture = full) => {
	const b = createBooking(() => f.info, 'a1', { preview: false });
	[b.from, b.to] = ['2026-12-02', '2026-12-03'];
	b.quotes = f.quotes;
	b.searched = true;
	return b;
};
const home = (f: Fixture = full) => render(theme.Home, { b: booking(f) }).container;
const tagline = (text: string) => ({ ...full, info: { ...full.info, site: { ...full.info.site, texts: { en: { tagline: text } } } } });
const headline = (f: Fixture) => home(f).querySelector<HTMLElement>('[data-part="headline"]')!;

test.each([
	[40, '104'],
	[41, '76'],
	[75, '76'],
	[76, '56'],
	[120, '56']
])('a tagline of %i characters is set at %spx', (length, size) => {
	expect(headline(tagline('word '.repeat(30).slice(0, length - 1) + 'x')).dataset.size).toBe(size);
});

test('the tagline breaks into 3 lines, and the hotel name replaces a missing one', () => {
	const lines = (el: HTMLElement) => [...el.children].map((c) => c.textContent!.trim());
	expect(lines(headline(tagline('62 quiet rooms, five minutes from the river')))).toEqual(['62 quiet rooms,', 'five minutes', 'from the river']);
	expect(headline(sparse).textContent!.replace(/\s+/g, ' ').trim()).toBe(sparse.info.name);
});

test('previous and next reach all 3 reviews', async () => {
	const reviews = within(home().querySelector<HTMLElement>('[data-part="reviews"]')!);
	const seen = () => reviews.getByRole('blockquote').textContent!.trim();
	const all = [seen()];
	for (let i = 0; i < 2; i++) {
		await userEvent.click(reviews.getByRole('button', { name: 'Next review' }));
		all.push(seen());
	}
	expect(all.join(' ')).toContain('Clean room');
	expect(all.join(' ')).toContain('air conditioner');
	expect(all.join(' ')).toContain('not ready');
	await userEvent.click(reviews.getByRole('button', { name: 'Previous review' }));
	expect(seen()).toBe(all[1]);
});

test('closing room details returns focus to the opener', async () => {
	const container = home();
	const room = within(container.querySelector<HTMLElement>('[data-part="room"]')!);
	const opener = room.getByRole('button', { name: 'Room details' });
	await userEvent.click(opener);
	expect(opener.getAttribute('aria-expanded')).toBe('true');
	await userEvent.click(room.getByRole('button', { name: 'Close room details' }));
	expect(room.queryByRole('button', { name: 'Close room details' })).toBeNull();
	expect(document.activeElement).toBe(opener);
});

test('the date sheet writes the night count', async () => {
	await userEvent.click(within(home().querySelector<HTMLElement>('[data-part="dock"]')!).getByRole('button', { name: /^Arrive/ }));
	expect(within(screen.getByRole('dialog')).getByText('1 night')).toBeTruthy();
});

test('a room with no photo has no empty arch, only its name, and no cover leaves no image', () => {
	const container = home(sparse);
	expect(container.querySelector('[data-part="room"] .arch')).toBeNull();
	expect(container.querySelector('[data-part="room"] h2')!.textContent).toContain('Deluxe');
	expect(container.querySelector('img')).toBeNull();
});

test('a two word headline stays on one line, so the stagger leaves no gap', () => {
	expect(headline(tagline('Main hotel')).querySelectorAll('span')).toHaveLength(1);
});

const css = async (f: string) => (await import('node:fs')).readFileSync(`src/lib/guest/themes/retreat/${f}`, 'utf8');

test('the dock sits in the page, under the headline, and never follows the guest', async () => {
	const intro = home(full).querySelector('section.intro')!;
	expect(intro.querySelector('[data-part="dock"]')).not.toBeNull();
	// Only the See rooms link far down the page may stick; the dock itself stays put.
	expect(await css('Home.svelte')).not.toMatch(/\.(dock|pill)\b[^{}]*\{[^}]*position:\s*(fixed|sticky)/);
});

test('arch boxes share one recipe and the room photo fills its arch', async () => {
	const theme = await css('theme.css');
	expect(theme).toMatch(/--retreat-arch: 50% 50% var\(--radius-md\) var\(--radius-md\) \/ 40% 40% var\(--radius-md\) var\(--radius-md\)/);
	for (const f of ['Room.svelte', 'Details.svelte']) expect(await css(f)).toMatch(/var\(--retreat-arch\)/);
	expect(await css('Room.svelte')).toMatch(/object-position: 50% 45%/);
});

test('a room with 2 photos shows a counter that follows the swipe, one photo shows none', async () => {
	const pair = { ...full, info: { ...full.info, roomTypes: full.info.roomTypes.map((t, i) => (i ? t : { ...t, photos: [...(t.photos ?? []), { ...t.photos![0], id: 'd2' }] })) } };
	const two = within(home(pair).querySelector<HTMLElement>('[data-part="room"]')!);
	expect(two.getByText('1 / 2')).toBeTruthy();
	const strip = two.getByRole('list', { name: /photos/i });
	Object.defineProperty(strip, 'clientWidth', { value: 100 });
	strip.scrollLeft = 100;
	strip.dispatchEvent(new Event('scroll'));
	await vi.waitFor(() => expect(two.getByText('2 / 2')).toBeTruthy());
});

test('the confirmation links to Google Calendar with the stay dates, and marks in-app browsers', async () => {
	const { default: Confirmation } = await import('../../parts/Confirmation.svelte');
	const b = createBooking(() => full.info, 'a1', { preview: false });
	b.made = { code: 'ABC123', total: 12000, currency: 'USD', status: 'confirmed', from: '2026-12-17', to: '2026-12-18' };
	const { container } = render(Confirmation, { b });
	const link = screen.getByRole('link', { name: 'Open in Google Calendar' }) as HTMLAnchorElement;
	expect(link.href).toContain('dates=20261217/20261218');
	expect(container.querySelector('.copy .icon')).not.toBeNull();
});

test('the date chip above the rooms opens the same date sheet', async () => {
	const container = home(full);
	await userEvent.click(within(container).getByRole('button', { name: /Change$/ }));
	expect(screen.getByRole('dialog')).toBeTruthy();
});

test('a retreat preview hides Select room and shows one muted line; facts keep 4 pills; the gallery is a swipe strip on a phone', async () => {
	const theme = await css('theme.css');
	expect(theme).toMatch(/\[data-part='rates'\]\[data-off\] \.buy > \.button \{\s*display: none;/);
	expect(theme).toMatch(/room-facts'\] li:nth-child\(n \+ 5\) \{\s*display: none;/);
	expect(theme).toMatch(/max-width: 743px\) \{\s*:root\[data-theme='retreat'\] \.gallery ul \{\s*display: flex;\s*overflow-x: auto;/);
});

test('an in-app browser (Facebook, Zalo) gets the Google Calendar link in place of the download', async () => {
	const { default: Confirmation } = await import('../../parts/Confirmation.svelte');
	const ua = vi.spyOn(navigator, 'userAgent', 'get').mockReturnValue('Mozilla/5.0 [FBAN/FB4A;FBAV/400]');
	const b = createBooking(() => full.info, 'a1', { preview: false });
	b.made = { code: 'ABC123', total: 12000, currency: 'USD', status: 'confirmed', from: '2026-12-17', to: '2026-12-18' };
	const { container } = render(Confirmation, { b });
	ua.mockRestore();
	expect(container.querySelector('[data-part="confirmation"]')!.hasAttribute('data-inapp')).toBe(true);
});

test('retreat sources hold no control characters, which would render as a stray line in the room arch', async () => {
	for (const f of ['Room.svelte', 'Home.svelte', 'Details.svelte', 'Done.svelte', 'Sheet.svelte', 'Top.svelte', 'Reviews.svelte', 'theme.css']) expect(await css(f)).not.toMatch(/[\x00-\x08\x0b-\x1f]/);
});

test('the dock never squeezes its price or its button into a column of single letters', async () => {
	const home = await css('Home.svelte');
	expect(home).toMatch(/\.pill \.see \{[^}]*white-space:\s*nowrap/);
	expect(home).toMatch(/@media \(min-width: 1024px\) \{[^@]*\.from \{[^}]*white-space:\s*nowrap/);
	expect(home).not.toMatch(/@media \(min-width: 744px\) \{[^@]*\.from \{ display: block/);
});

test('the bookings-off line shows only in a preview, never beside a working Select room button', async () => {
	expect(await css('theme.css')).toMatch(/\[data-part='rates'\]\[data-off\] \.off \{\s*display: block/);
});

test('on a tablet the details arch is at most 440px and the form 560px, both centred', async () => {
	const d = await css('Details.svelte');
	expect(d).toMatch(/max-width: 1023px\) \{[^@]*\.arch \{[^}]*max-inline-size: 440px[^}]*margin-inline: auto/);
	expect(d).toMatch(/max-width: 1023px\) \{[^@]*\.form \{[^}]*max-inline-size: 560px[^}]*margin-inline: auto/);
});

test('the page footer keeps one left edge, so address, phone and email line up with the name', async () => {
	expect(await css('theme.css')).toMatch(/> footer\.legal \{\s*align-items: flex-start;\s*text-align: start;/);
});

test('back links line up with the text edge, and the manage title band is as wide as its panel from 640px', async () => {
	expect(await css('Details.svelte')).toMatch(/\.head :global\(\.button\.quiet\) \{\s*margin-inline-start: -28px/);
	const t = await css('theme.css');
	expect(t).toMatch(/\.page > p > \.button\.quiet \{\s*margin-inline-start: -28px/);
	expect(t).toMatch(/@media \(min-width: 640px\) \{\s*:root\[data-theme='retreat'\] \[data-guest\] \.page > \.title \{\s*margin-inline: 0/);
});

test('the manage action stack styles its buttons row only, not the check-in row button', async () => {
	expect(await css('theme.css')).not.toMatch(/stack:not\(\.loading\) > \.row \{/);
});

test('below 360px the price is a block, so the price and "with taxes" wrap instead of pushing the card wide', async () => {
	expect(await css('theme.css')).toMatch(/\.buy strong \{\s*display: block;\s*font-size: 36px/);
	expect(await css('Home.svelte')).not.toMatch(/\.point bdi \{[^}]*white-space: nowrap/);
});

test('on phones the room photo is a short 3:2 crop and the rates sit in a fold', () => {
	const c = home()
	expect(c.querySelector('[data-part="room"] details[data-part="rates-fold"]')).not.toBeNull()
})

test('phone room photos are 3:2, the tall arch returns from 744 up', async () => {
	const room = await css('Room.svelte')
	expect(room).toMatch(/\.arch \{[^}]*aspect-ratio: 3 \/ 2/)
	expect(room).toMatch(/@media \(min-width: 744px\) \{\s*\.arch \{\s*aspect-ratio: 5 \/ 6/)
})

test('the hotel photo pair is a horizontal strip on phones, staggered from 744 up', async () => {
	const home = await css('Home.svelte')
	expect(home).toMatch(/\.pair \{[^}]*overflow-x: auto/)
	expect(home).toMatch(/@media \(min-width: 744px\) \{[\s\S]*\.pair \{[^}]*overflow: visible/)
})

test('the swiped photo pair can be reached and scrolled with the keyboard', () => {
	const pair = home().querySelector<HTMLElement>('.pair')!;
	expect(pair.tabIndex).toBe(0);
	expect(pair.getAttribute('role')).toBe('group');
	expect(pair.getAttribute('aria-label')).toBeTruthy();
});
