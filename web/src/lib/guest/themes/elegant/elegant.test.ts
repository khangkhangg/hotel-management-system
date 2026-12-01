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

test("room 2's overlapping photo appears only with a second photo", () => {
	expect(home().querySelector('[data-part="overlap"]')).toBeNull();
	const [deluxe, suite] = full.info.roomTypes;
	const photos = ['s1', 's2'].map((id) => ({ id, caption: id, width: 1600, height: 1067 }));
	const two = { ...full, info: { ...full.info, roomTypes: [deluxe, { ...suite, photos }] } };
	expect(home(two).querySelectorAll('[data-part="overlap"]')).toHaveLength(1);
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
