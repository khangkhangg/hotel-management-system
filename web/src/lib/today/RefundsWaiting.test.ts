import { render, screen, fireEvent, within, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import RefundsWaiting from './RefundsWaiting.svelte';

const api = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { today: '2026-12-01' } }));

const refund = { id: 'r1', code: 'AB12', guestName: 'Pham Linh', amount: 450000, reason: 'Left early', currency: 'USD' };
beforeEach(() => {
	api.get.mockReset().mockResolvedValue({ pendingRefunds: [refund] });
	api.post.mockReset().mockResolvedValue(undefined);
});

test('a list that does not load shows the reason and a retry, never nothing', async () => {
	api.get.mockRejectedValueOnce(new Error('offline'));
	render(RefundsWaiting);
	expect((await screen.findByRole('alert')).textContent).toMatch(/refunds/i);
	await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
	expect(await screen.findByRole('button', { name: 'Pham Linh (AB12)' })).toBeTruthy();
	expect(screen.queryByRole('alert')).toBeNull();
});

test('the Approve button in the list opens the refund to confirm and decides nothing yet', async () => {
	render(RefundsWaiting);
	await fireEvent.click(await screen.findByRole('button', { name: /^Approve \$4,500\.00 ?Pham Linh$/ }));
	expect(screen.getByRole('dialog', { name: 'Refund for Pham Linh' })).toBeTruthy();
	expect(api.post).not.toHaveBeenCalled();
});

test('the guest opens a panel with the detail, and it can be approved there', async () => {
	render(RefundsWaiting);
	await fireEvent.click(await screen.findByRole('button', { name: 'Pham Linh (AB12)' }));
	const panel = screen.getByRole('dialog', { name: 'Refund for Pham Linh' });
	expect(within(panel).getByText('Left early')).toBeTruthy();
	expect(within(panel).getByRole('button', { name: 'Reject' })).toBeTruthy();
	expect(api.post).not.toHaveBeenCalled();
	await fireEvent.click(within(panel).getByRole('button', { name: 'Approve $4,500.00' }));
	await waitFor(() => expect(api.post).toHaveBeenCalledWith('/api/refunds/r1/approve'));
	await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
});

test('the Reject button opens the panel and needs a reason before it rejects', async () => {
	render(RefundsWaiting);
	await fireEvent.click(await screen.findByRole('button', { name: /^Reject/ }));
	const panel = screen.getByRole('dialog', { name: 'Refund for Pham Linh' });
	expect(api.post).not.toHaveBeenCalled();
	const reject = within(panel).getByRole('button', { name: 'Reject' });
	expect((reject as HTMLButtonElement).disabled).toBe(true);
	await fireEvent.input(within(panel).getByLabelText(/Reason for rejecting/), { target: { value: 'Guest agreed to a credit' } });
	await fireEvent.click(reject);
	await waitFor(() => expect(api.post).toHaveBeenCalledWith('/api/refunds/r1/reject', { reason: 'Guest agreed to a credit' }));
});

test('the panel says who asked for the refund', async () => {
	api.get.mockResolvedValue({ pendingRefunds: [{ ...refund, askedBy: 'Lan Pham' }] });
	render(RefundsWaiting);
	await fireEvent.click(await screen.findByRole('button', { name: 'Pham Linh (AB12)' }));
	expect(within(screen.getByRole('dialog', { name: 'Refund for Pham Linh' })).getByText('Lan Pham')).toBeTruthy();
});
