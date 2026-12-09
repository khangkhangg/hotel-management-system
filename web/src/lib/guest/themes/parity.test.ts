// Every theme shows the same prices, rules, consent and fields. A new theme folder is picked up by itself.
import { render } from '@testing-library/svelte';
import { describe, expect, test, vi } from 'vitest';
import { createBooking, type Booking } from '../booking.svelte.ts';
import { dong, full, monthly, sparse, type Fixture } from './fixtures.ts';
import { themes } from './index.ts';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));

const rule = 'No charge if you cancel 2 or more days before arrival. After that, the first night is charged.';

function booking(f: Fixture, from = '2026-12-02', to = '2026-12-03'): Booking {
	const b = createBooking(() => f.info, 'a1', { preview: false });
	[b.from, b.to] = [from, to];
	b.quotes = f.quotes;
	b.searched = true;
	b.kind = 'hotel';
	return b;
}

const text = (el: Element) => (el.textContent ?? '').replace(/\s+/g, ' ');
const emptyImages = (el: Element) => [...el.querySelectorAll('img')].filter((i) => !i.getAttribute('src'));
const labels = (el: Element) => [...el.querySelectorAll('#guest-form label, #guest-form legend')].map(text).map((s) => s.trim());

describe.each(Object.values(themes))('$name', (theme) => {
	test.each([['full', full], ['sparse', sparse], ['dong', dong]] as const)('rooms with %s content', (_, f) => {
		const b = booking(f);
		const { container } = render(theme.Home, { b });
		expect(container.querySelectorAll('h1')).toHaveLength(1);
		expect(text(container.querySelector('h1')!)).toContain(f.info.name);
		for (const q of Object.values(f.quotes)) expect(text(container)).toContain(b.money(q.total));
		expect(text(container).split(rule).length - 1).toBeGreaterThanOrEqual(Object.keys(f.quotes).length);
		expect(text(container)).toContain('2 left');
		expect(emptyImages(container)).toEqual([]);
		if (f.info.legal.name) expect(text(container.querySelector('footer')!)).toContain(f.info.legal.name);
	});

	test('the home screen shows the hotel logo', () => {
		const { container } = render(theme.Home, { b: booking({ ...full, info: { ...full.info, site: { ...full.info.site, logo: 'lg1' } } }) });
		expect(container.querySelector('img[src$="/photos/lg1"]')).not.toBeNull();
	});

	test('the header shows the hotel logo once on the landing, details and confirmation pages', async () => {
		const withLogo = { ...full, info: { ...full.info, site: { ...full.info.site, logo: 'lg1' } } };
		const logos = (c: Element) => c.querySelectorAll('header img[src$="/photos/lg1"]').length;
		expect(logos(render(theme.Home, { b: booking(withLogo) }).container)).toBe(1);
		const b = booking(withLogo);
		await b.select('deluxe', 'p1');
		expect(logos(render(theme.Details, { b }).container)).toBe(1);
		b.made = { code: 'ABC123', total: 12000, currency: 'USD', status: 'confirmed' };
		b.step = 'done';
		expect(logos(render(theme.Done, { b }).container)).toBe(1);
	});

	test('sparse content leaves no dead button or empty frame', () => {
		const { container } = render(theme.Home, { b: booking(sparse) });
		expect(container.querySelector('a[href^="tel:"]')).toBeNull();
		expect([...container.querySelectorAll('a, button')].filter((x) => text(x).trim() === 'Call')).toEqual([]);
		expect([...container.querySelectorAll('h2, h3')].map(text).filter((h) => /Guest reviews|Photos/.test(h))).toEqual([]);
		expect(container.querySelectorAll('img')).toHaveLength(0);
	});

	test.each([['full', full], ['sparse', sparse], ['dong', dong]] as const)('details with %s content', async (_, f) => {
		const b = booking(f);
		await b.select('deluxe', 'p1');
		const { container } = render(theme.Details, { b });
		expect(container.querySelectorAll('h1')).toHaveLength(1);
		expect(text(container)).toContain(b.money(f.quotes.p1.total));
		expect(text(container)).toContain(rule);
		expect(text(container)).toContain('Includes VAT 8%:');
		expect(labels(container).map((l) => l.split(/(?<=[a-z])(?=[A-Z])/)[0])).toEqual(['Full name', 'Email', 'Phone (optional)', 'Expected arrival time (optional)', 'Special requests (optional)', 'How would you like to pay?', 'Bank transfer', 'Pay at the hotel']);
		expect(emptyImages(container)).toEqual([]);
	});

	test('an offer keeps its allergen lines and consent text, in the same field order', () => {
		const b = booking(full);
		const offer = full.quotes.p1.offers![0];
		b.chosen = { typeId: 'deluxe', planId: 'p1', offer };
		b.requoted = { ...full.quotes.p1, total: offer.total };
		b.step = 'details';
		const { container } = render(theme.Details, { b });
		const page = text(container);
		expect(page).toContain('Contains Eggs, Gluten');
		expect(page).toContain('I agree that the hotel uses these allergy answers to prepare our meals.');
		expect(page).toContain('Kitchen and hotel staff can read them, and they are erased with our guest details.');
		const at = ['Full name', 'Email', 'Phone (optional)', 'Guest 1: dish', 'Guest 1: allergies', 'I agree', 'How would you like to pay?'].map((s) => page.indexOf(s));
		expect(at).toEqual([...at].sort((x, y) => x - y));
		expect(at).not.toContain(-1);
	});

	test('the confirmation shows the code, the amount and the seller', () => {
		const b = booking(full);
		b.made = { code: 'MH-4827', status: 'pending', currency: 'USD', total: 12000, bankDetails: 'Account: 123' };
		b.step = 'done';
		const { container } = render(theme.Done, { b });
		expect(container.querySelectorAll('h1')).toHaveLength(1);
		for (const s of ['MH-4827', '$120.00', 'Account', full.info.legal.name]) expect(text(container)).toContain(s);
		expect(emptyImages(container)).toEqual([]);
	});

	test('a long stay shows its amounts and deposit, and its limit', () => {
		const stay = render(theme.Home, { b: booking(monthly, '2027-01-10', '2027-04-10') });
		for (const s of ['$4,260.00 for 90 nights', '$1,960.00', 'deposit of $500.00']) expect(text(stay.container)).toContain(s);
		stay.unmount();
		const short = render(theme.Home, { b: booking(monthly, '2027-01-10', '2027-01-20') });
		expect(text(short.container)).toContain('Stay 28 nights or more for a monthly price.');
	});

	test('check-in time sits by the stay bar and the photo credit is in the footer', () => {
		const { container } = render(theme.Home, { b: booking(full) });
		expect(container.querySelector('[data-part="times"]')?.textContent).toContain('14:00');
		expect(container.querySelector('footer')?.textContent).toContain('Photos supplied by the hotel');
		const bare = render(theme.Home, { b: booking(sparse) });
		expect(text(bare.container)).not.toContain('Photos supplied by the hotel');
	});
});
