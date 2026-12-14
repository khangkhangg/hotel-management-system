// Faults found on the live demo's booking pages: one test each.
import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { createBooking } from './booking.svelte.ts';
import { plainDates } from './monthly.ts';
import Notices from './parts/Notices.svelte';
import RateList from './parts/RateList.svelte';
import StaySummary from './parts/StaySummary.svelte';
import { full } from './themes/fixtures.ts';
import { themes } from './themes/index.ts';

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

test('the nights of a long stay fold into one line', () => {
	const b = booking('2026-12-02', '2026-12-12');
	const nights = Array.from({ length: 10 }, (_, i) => ({ description: `Deluxe, night of 2026-12-${String(i + 2).padStart(2, '0')}`, amount: 100 }));
	b.quotes = { p1: { ...full.quotes.p1, lines: [...nights, { description: 'VAT 8%', amount: 80 }] } };
	b.select('deluxe', 'p1');
	const { container } = render(StaySummary, { b });
	const fold = container.querySelector('details[data-part="nights"]')!;
	expect(fold.querySelector('summary')!.textContent).toMatch(/10 nights.*\$10\.00/);
	expect(fold.querySelectorAll('li')).toHaveLength(10);
});

test('a price per night shows even when the total does not divide evenly', () => {
	const b = booking('2026-12-02', '2026-12-05');
	b.quotes = { p1: { ...full.quotes.p1, total: 10000 } };
	render(RateList, { b, card: b.cards[0] });
	expect(screen.getByText('per night', { exact: false, selector: 'p' })).toHaveTextContent('$33.33 per night');
});

test.each(Object.keys(themes) as (keyof typeof themes)[])('the %s Arabic stay line uses the Arabic comma', (name) => {
	const b = booking('2026-12-02', '2026-12-04');
	b.locale = 'ar';
	const text = render(themes[name]!.Home, { b }).container.textContent!;
	expect(text).toContain('، ');
	expect(text.match(/.{40}[\u0600-\u06FF], .{20}/)?.[0]).toBeUndefined();
});

test('an Arabic bill line puts the Arabic comma after the room name', () => {
	expect(plainDates('Standard City View, night of 2026-12-02', 'ar')).toMatch(/^Standard City View، ليلة/);
	expect(plainDates('Standard City View, night of 2026-12-02', 'en')).toMatch(/^Standard City View, night of /);
});

test.each([['ar', '←', '→'], ['en', '→', '←']])('the %s date arrow points from arrival to departure', (locale, shown, never) => {
	const b = booking('2026-12-02', '2026-12-04');
	b.locale = locale;
	b.select('deluxe', 'p1');
	const text = render(StaySummary, { b }).container.textContent!;
	expect(text).toContain(shown);
	expect(text).not.toContain(never);
});

test('the price details on a room card fold a long stay like the summary', () => {
	const b = booking('2026-12-02', '2026-12-11');
	const nights = Array.from({ length: 9 }, (_, i) => ({ description: `Deluxe, night of 2026-12-${String(i + 2).padStart(2, '0')}`, amount: 100 }));
	const card = b.cards[0]!;
	b.quotes = Object.fromEntries(card.plans.map(({ plan }) => [plan.id, { ...full.quotes.p1, lines: nights }]));
	const { container } = render(RateList, { b, card: b.cards[0] });
	expect(container.querySelector('details.nights details[data-part="nights"] > summary')!.textContent).toMatch(/9 nights/);
});
