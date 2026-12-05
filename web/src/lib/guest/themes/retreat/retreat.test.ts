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
