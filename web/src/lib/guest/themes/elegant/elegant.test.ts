import { render, screen, within } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { createBooking } from '../../booking.svelte.ts';
import { full, sparse, type Fixture } from '../fixtures.ts';
import theme from './index.ts';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));

test('the folded phone summary gets no second double rule and no padding of its own', async () => {
	const { readFileSync } = await import('node:fs');
	const css = readFileSync('src/lib/guest/themes/elegant/theme.css', 'utf8');
	expect(css).not.toMatch(/\[data-part='summary'\] > :is\(ul, details\)/);
	expect(css).toMatch(/\[data-part='summary'\] > details \{\s*padding: 0;/);
});

const booking = (f: Fixture = full) => {
	const b = createBooking(() => f.info, 'a1', { preview: false });
	[b.from, b.to] = ['2026-12-02', '2026-12-03'];
	b.quotes = f.quotes;
	b.searched = true;
	return b;
};
const home = (f: Fixture = full) => render(theme.Home, { b: booking(f) }).container;

test('names over 18 characters get the smaller class', () => {
	expect(home().querySelector('h1')!.classList.contains('long')).toBe(false);
	expect(home(sparse).querySelector('h1')!.classList.contains('long')).toBe(true);
});

test('Arriving, Leaving and Guests are 3 buttons that open the dates sheet', async () => {
	const stay = within(home().querySelector<HTMLElement>('[data-part="stay"]')!);
	for (const name of [/^Arriving/, /^Leaving/, /^Guests/]) expect(stay.getByRole('button', { name })).toBeTruthy();
	await userEvent.click(stay.getByRole('button', { name: /^Arriving/ }));
	const sheet = within(screen.getByRole('dialog'));
	expect(sheet.getByRole('button', { name: 'Show rooms' })).toBeTruthy();
	for (const name of ['Adults', 'Children', 'Rooms']) expect(sheet.getByRole('group', { name })).toBeTruthy();
});

test('the reserve bar reads the lowest price', () => {
	expect(home().querySelector('[data-part="reserve"]')!.textContent).toContain('Reserve, from $120.00');
});

test('room details open full screen with the facts and rates, then close', async () => {
	const container = home();
	await userEvent.click(within(container).getAllByRole('button', { name: 'Room details' })[0]);
	const dialog = within(screen.getByRole('dialog'));
	expect(dialog.getByText('1 king bed')).toBeTruthy();
	expect(dialog.getByText('$120.00')).toBeTruthy();
	await userEvent.click(dialog.getByRole('button', { name: 'Close room details' }));
	expect(screen.queryByRole('dialog')).toBeNull();
});

test('without a cover the name sits on powder with no photo', () => {
	expect(home(sparse).querySelector('[data-part="hero"] img')).toBeNull();
	expect(home().querySelector('[data-part="hero"] img')).not.toBeNull();
});

test('a price line keeps its name at the start, only bank rows push their value to the end', async () => {
	const { readFileSync } = await import('node:fs');
	const css = readFileSync('src/lib/guest/themes/elegant/theme.css', 'utf8');
	expect(css).toMatch(/\[data-part='confirmation'\] li\.line > span \{\s*margin-inline-start: 0;\s*text-align: start;/);
});
