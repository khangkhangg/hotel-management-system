// Faults found on the live demo's booking pages: one test each.
import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { createBooking } from './booking.svelte.ts';
import Notices from './parts/Notices.svelte';
import { full } from './themes/fixtures.ts';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));

const booking = (from: string, to: string) => {
	const b = createBooking(() => full.info, 'a1', { preview: false });
	[b.from, b.to] = [from, to];
	b.quotes = full.quotes;
	b.searched = true;
	return b;
};

test('a stay over 30 nights is stopped at the date choice with the reason', () => {
	const b = booking('2026-12-02', '2027-01-03');
	expect(b.tooLong).toBe(true);
	render(Notices, { b });
	expect(screen.getByText(/Online stays go up to 30 nights\./)).toBeInTheDocument();
});
