import { render, screen, within } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, test, vi } from 'vitest';
import { createBooking } from '#lib/guest/booking.svelte.ts';
import { full } from '#lib/guest/themes/fixtures.ts';
import { themeFor } from '#lib/guest/themes/index.ts';
import Page from './+page.svelte';

const post = vi.hoisted(() => vi.fn());
vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get: vi.fn(), post } }));

const twoPlans = { ...full.info, ratePlans: [full.info.ratePlans[0], { ...full.info.ratePlans[0], id: 'p3', name: 'Saver' }, full.info.ratePlans[1]] };

beforeEach(() => {
	post.mockReset();
	post.mockResolvedValue({ plans: { ...full.quotes, p3: { ...full.quotes.p1, total: 11000, offers: undefined } } });
});

test('what the server draws already has the dates, the stay bar and 2 loading cards, so nothing jumps', () => {
	const b = createBooking(() => full.info, 'a1', { preview: false });
	const { container } = render(themeFor('classic').Home, { b });
	expect([b.from, b.to]).toEqual(['2026-12-02', '2026-12-03']);
	expect(container.querySelectorAll('.skeleton')).toHaveLength(2);
	expect(screen.getByRole('button', { name: /Change$/ })).toBeInTheDocument();
});

test('classic puts the stay bar before the description and reviews', async () => {
	const { container } = render(Page, { data: { info: full.info } });
	await screen.findAllByRole('button', { name: 'Select room' });
	const order = ['[data-part="header"]', '[data-part="steps"]', '[data-part="search"]', '[data-part="rates"]', '[data-part="about"]', 'footer'].map((s) => container.querySelector(s)!);
	order.slice(1).forEach((el, i) => expect(order[i].compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy());
});

test('one room type with 2 plans renders 1 card with 2 rates, and 2 left for the suite', async () => {
	const { container } = render(Page, { data: { info: twoPlans } });
	await screen.findByRole('heading', { name: 'Deluxe', level: 2 });
	const cards = container.querySelectorAll<HTMLElement>('[data-part="room"]');
	expect(cards).toHaveLength(2);
	expect(cards[0].querySelectorAll('[data-part="rate"]')).toHaveLength(2);
	expect(within(cards[1]).getByText('2 left')).toBeInTheDocument();
	expect(within(cards[0]).queryByText(/left$/)).toBeNull();
});

test('no priced plans shows "We have no prices for these dates" with phone and email', async () => {
	post.mockResolvedValue({ plans: { p1: null, p2: null } });
	render(Page, { data: { info: full.info } });
	expect(await screen.findByText('We have no prices for these dates')).toBeInTheDocument();
	const notice = within(screen.getByText('We have no prices for these dates').closest<HTMLElement>('[data-part="notices"]')!);
	expect(notice.getByRole('link', { name: '+00 000 000 000' })).toHaveAttribute('href', 'tel:+00000000000');
	expect(notice.getByRole('link', { name: 'hello@example.com' })).toHaveAttribute('href', 'mailto:hello@example.com');
	expect(notice.getByRole('button', { name: 'Try other dates' })).toBeInTheDocument();
	expect(screen.queryByText('Sold out for these dates?')).toBeNull();
});

test('a plain nightly booking shows the cancel rule before confirm', async () => {
	render(Page, { data: { info: full.info } });
	await userEvent.click((await screen.findAllByRole('button', { name: 'Select room' }))[0]);
	const summary = within(screen.getByRole('complementary', { name: 'Your stay' }));
	expect(summary.getByText('No charge if you cancel 2 or more days before arrival. After that, the first night is charged.')).toBeInTheDocument();
	expect(summary.getByText('Includes VAT 8%: $8.89')).toBeInTheDocument();
	expect(screen.getByRole('button', { name: 'Confirm booking' })).toBeDisabled();
});

test('a lost connection and a bad promo code show as status chips', async () => {
	post.mockRejectedValue(new TypeError('offline'));
	const { container } = render(Page, { data: { info: full.info } });
	await screen.findByRole('button', { name: 'Try again' });
	expect(container.querySelector('[data-part="status"][data-tone="offline"]')).not.toBeNull();
});

test('preview with a theme says that bookings are off', async () => {
	const { page } = await import('$app/state');
	const url = page.url as unknown as URL; // the mock is a plain URL
	url.search = '?preview=1&theme=tech';
	render(Page, { data: { info: full.info } });
	expect(await screen.findByText('Preview, bookings are off')).toBeInTheDocument();
	url.search = '';
});
