// Guest-site findings from round 4: one test per finding that has logic.
import { readFileSync } from 'node:fs';
import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { createBooking } from './booking.svelte.ts';
import { bankFields } from './stay.ts';
import RateList from './parts/RateList.svelte';
import { full, type Fixture } from './themes/fixtures.ts';
import { themes } from './themes/index.ts';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));

const css = (p: string) => readFileSync(`src/lib/guest/${p}`, 'utf8');

function booking(f: Fixture = full) {
	const b = createBooking(() => f.info, 'a1', { preview: false });
	[b.from, b.to] = ['2026-12-02', '2026-12-04'];
	b.quotes = f.quotes;
	b.searched = true;
	return b;
}

test('a new step opens at the top of the page', () => {
	const scrollTo = vi.fn();
	vi.stubGlobal('scrollTo', scrollTo);
	const b = booking();
	b.step = 'details';
	expect(scrollTo).toHaveBeenCalledWith(0, 0);
	vi.unstubAllGlobals();
});

test('bank text without a label gets the bank label, so every row has a name and a copy button', () => {
	expect(bankFields('Vietcombank, Account: 123', 'Bank')).toEqual([{ label: 'Bank', value: 'Vietcombank' }, { label: 'Account', value: '123' }]);
});

test('the confirmation has the status as its one h1 and the room before the extras in the elegant theme', async () => {
	const b = booking();
	await b.select('deluxe', 'p1');
	b.made = { code: 'MH-1', status: 'confirmed', currency: 'USD', total: 12000, bankDetails: 'Vietcombank, Account: 123', rooms: 1, lines: [{ description: 'Breakfast', amount: 100 }, { description: `${b.typeName}, night of Wed`, amount: 900 }] };
	b.step = 'done';
	const { container } = render(themes.elegant!.Done, { b });
	expect(container.querySelectorAll('h1')).toHaveLength(1);
	expect(container.querySelector('h1')!.textContent).toContain('Your booking is confirmed');
	const lines = [...container.querySelectorAll('li.line')].map((l) => l.textContent);
	expect(lines[0]).toContain('night of');
	expect(screen.getByRole('button', { name: /Copy Bank/ })).toBeTruthy();
	expect(screen.getByRole('button', { name: /Copy Booking code/ })).toBeTruthy();
});

test('a price that does not divide by the nights says the price per night is about that', () => {
	const b = booking({ ...full, quotes: { ...full.quotes, p1: { ...full.quotes.p1, total: 219937 } } });
	const { container } = render(RateList, { b, card: b.cards[0] });
	expect(container.textContent).toContain('about $1,099.69 per night');
	expect(container.textContent).toContain('2 nights');
});

test('elegant: no tick marks at the title edges, balanced title, nights shown while picking, 44 px day cells', () => {
	const home = css('themes/elegant/Home.svelte');
	expect(home).not.toMatch(/h1::before/);
	expect(home).toMatch(/h1 \{\s*text-wrap: balance/);
	expect(css('themes/elegant/StaySheet.svelte')).toContain("b.t('guest.nights'");
	expect(css('parts/Calendar.svelte')).toContain('repeat(7, minmax(0, 1fr))');
});

test('classic reviews say the rating once', () => {
	const home = css('themes/classic/Home.svelte');
	expect(home).not.toContain('<strong><bdi>{reviews.average}</bdi></strong>');
});

test('modern amenities are chips', () => {
	const b = booking({ ...full, info: { ...full.info, site: { ...full.info.site, amenities: ['wifi', 'pool'] } } });
	const { container } = render(themes.modern!.Home, { b });
	expect(container.querySelectorAll('.amenities li')).toHaveLength(2);
});

test('a bank transfer booking says how much to send now and how much is paid at the hotel', () => {
	const b = booking();
	b.step = 'done';
	b.made = { code: 'MH-1', status: 'pending', currency: 'USD', total: 20000, depositNow: 6000, bankDetails: 'Vietcombank', rooms: 1, lines: [] };
	const { container } = render(themes.elegant!.Done, { b });
	expect(container.textContent).toContain('Send $60.00 now to keep your room.');
	expect(container.textContent).toContain('The other $140.00 is paid at the hotel.');
	b.made = { ...b.made, depositNow: undefined };
	const whole = render(themes.elegant!.Done, { b });
	expect(whole.container.textContent).not.toContain('paid at the hotel');
});
