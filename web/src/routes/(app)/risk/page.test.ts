import { render, screen, fireEvent, within, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import { ApiError } from '#lib/api.ts';
import Page from './+page.svelte';

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post } }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

const item = { reservationId: 'res1', code: 'SUN-1', guest: 'Felix Wagner', score: 80, level: 'high', status: 'review', createdAt: '', askedAt: null, channel: 'direct', total: 9000, currency: 'USD', reasons: [] };
// One card payment of 90.00 with 20.00 already given back.
const folio = { payments: [{ id: 'pay1', amount: 9000, refunds: [{ amount: 2000, status: 'done' }, { amount: 500, status: 'rejected' }] }] };

beforeEach(() => {
	post.mockReset();
	get.mockImplementation(async (path: string) => (path === '/api/risk' ? [item] : path === '/api/reservations/res1/folio' ? folio : []));
});

async function openCancel() {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: /Check Felix Wagner/ }));
	await fireEvent.click(screen.getByRole('button', { name: 'Cancel stay' }));
	return screen.getByRole('dialog', { name: "Cancel Felix Wagner's stay?" });
}

test('the cancel dialog names the refund, makes it and then cancels the stay', async () => {
	post.mockResolvedValue({ status: 'done' });
	const dialog = await openCancel();
	await fireEvent.click(await within(dialog).findByRole('button', { name: 'Cancel stay and refund $70.00' }));
	await waitFor(() => expect(post).toHaveBeenCalledTimes(2));
	expect(post.mock.calls[0]).toEqual(['/api/payments/pay1/refunds', { amount: 7000, reason: 'Booking cancelled after a risk check' }]);
	expect(post.mock.calls[1]).toEqual(['/api/risk/res1/decline']);
});

test('a refund that fails leaves the stay booked', async () => {
	post.mockRejectedValue(new ApiError(502, 'provider_x', 'The card provider did not refund.'));
	const dialog = await openCancel();
	await fireEvent.click(await within(dialog).findByRole('button', { name: /and refund/ }));
	expect(await screen.findByText(/did not refund/)).toBeInTheDocument();
	expect(post).toHaveBeenCalledTimes(1);
});

const upcoming = (n: number) => Array.from({ length: n }, (_, k) => ({ reservationId: `up${k}`, code: `SRC-${k}`, guest: `Guest ${k}`, phone: k === 0 ? '+84 90 111 2222' : '', source: 'expedia', arrival: '2026-12-10', score: 50, level: 'medium', reasons: [] }));

test('all twelve likely cancellations are listed and the heading says twelve', async () => {
	get.mockImplementation(async (path: string) => (path.startsWith('/api/cancel-risk') ? upcoming(12) : []));
	render(Page);
	expect(await screen.findByRole('heading', { name: 'Likely cancellations (12)' })).toBeInTheDocument();
	expect(screen.getAllByRole('button', { name: /^Open booking ?Guest \d+/ })).toHaveLength(12);
});

test('a likely cancellation row opens its booking', async () => {
	const booking = { id: 'up0', code: 'SRC-0', status: 'confirmed', total: 0, currency: 'USD', source: 'direct', createdAt: '', guest: { id: 'g', name: 'Guest 0' }, rooms: [] };
	get.mockImplementation(async (path: string) => (path.startsWith('/api/cancel-risk') ? upcoming(1) : path === '/api/reservations/up0' ? booking : path.endsWith('/folio') ? { lines: [], payments: [], periods: [], total: 0, paid: 0, refunded: 0, balance: 0, currency: 'USD' } : path.endsWith('/cancel-risk') ? { score: 50, level: 'medium', reasons: [] } : path.endsWith('/thread') ? { pinned: [], items: [] } : []));
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: /Guest 0/ }));
	await waitFor(() => expect(get).toHaveBeenCalledWith('/api/reservations/up0'));
});

test('dates in the lists read like the rest of the app, not as ISO', async () => {
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/cancel-risk') ? [{ reservationId: 'u1', code: 'SRC-1', guest: 'Imported guest', arrival: '2026-12-09', score: 60, level: 'medium', reasons: [] }]
		: path.startsWith('/api/overbooking-hints') ? [{ date: '2026-12-12', roomType: 'Deluxe', rooms: 10, booked: 10, expected: 2, suggestedExtra: 1 }]
		: path.startsWith('/api/waitlist') ? [{ name: 'Maria', email: 'm@example.com', arrive: '2026-12-12', depart: '2026-12-14', adults: 2, notified: false }] : []
	);
	render(Page);
	await screen.findByText(/SRC-1/);
	expect(document.body.textContent).not.toMatch(/2026-12-\d\d/);
});

test('the cancel dialog makes keeping the stay the main button, so the harmful choice does not look the same', async () => {
	const dialog = await openCancel();
	expect(within(dialog).getByRole('button', { name: 'Keep the stay' }).className).toContain('primary');
	expect(within(dialog).getByRole('button', { name: /^Cancel stay/ }).className).not.toContain('primary');
});

test('a likely cancellation names the guest, the channel and a phone to call, or says there is none', async () => {
	get.mockImplementation(async (path: string) => (path.startsWith('/api/cancel-risk') ? upcoming(2) : []));
	render(Page);
	const call = await screen.findByRole('link', { name: 'Call +84 90 111 2222' });
	expect(call).toHaveAttribute('href', 'tel:+84901112222');
	expect(screen.getByText(/SRC-0 · Expedia/)).toBeInTheDocument();
	expect(screen.getByText(/No phone number: open the booking/)).toBeInTheDocument();
});
