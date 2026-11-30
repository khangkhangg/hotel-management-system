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
