import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import ApprovalsWaiting from './ApprovalsWaiting.svelte';

const api = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(async () => {}) }));
vi.mock('#lib/api.ts', () => ({ api, errorText: (e: Error) => e.message }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { currency: 'USD', timeZone: 'UTC' } }));

const list = {
	id: 'r1', kind: 'purchase', approver: 'owner', askedBy: 'Kitchen', askedAt: '2026-11-30T07:10:00Z', decideBy: '2026-12-01T07:10:00Z', thenTo: 'Daniel', passed: false,
	figures: { rule: 'over_budget', from: '2026-11-30', to: '2026-12-03', lines: 16, total: 11400, spent: 93000, budget: 100000, limit: 100000, period: 'month', buyNow: 6900, wait: 4500 }
};

beforeEach(() => {
	api.post.mockClear();
	api.get.mockReset().mockResolvedValue({ approvals: [structuredClone(list)] });
});

test('a request shows its effect and is approved in 2 taps', async () => {
	render(ApprovalsWaiting);
	await fireEvent.click(await screen.findByRole('button', { name: 'Review: Buy list over budget' }));
	expect(screen.getByText('$114.00')).toBeInTheDocument();
	expect(screen.getByText('-$44.00')).toBeInTheDocument();
	expect(screen.getByText('The cook may buy $69.00 now. The other $45.00 waits.')).toBeInTheDocument();
	expect(screen.getByText('Decide by Dec 1, 7:10 AM, then Daniel')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Approve $114.00' }));
	await waitFor(() => expect(api.post).toHaveBeenCalledWith('/api/meals/approvals/r1/approve', { reason: '' }));
});

test('rejecting needs a reason', async () => {
	render(ApprovalsWaiting);
	await fireEvent.click(await screen.findByRole('button', { name: 'Review: Buy list over budget' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Reject' }));
	expect(screen.getByRole('alert')).toHaveTextContent('Give a reason to reject it.');
	expect(api.post).not.toHaveBeenCalled();
	await fireEvent.input(screen.getByLabelText('Reason, needed to reject'), { target: { value: 'Buy for 2 days' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Reject' }));
	await waitFor(() => expect(api.post).toHaveBeenCalledWith('/api/meals/approvals/r1/reject', { reason: 'Buy for 2 days' }));
});

test('nothing waiting hides the section, and a failed load offers Retry', async () => {
	api.get.mockResolvedValue({ approvals: [] });
	const first = render(ApprovalsWaiting);
	await waitFor(() => expect(api.get).toHaveBeenCalled());
	expect(screen.queryByRole('heading')).toBeNull();
	first.unmount();
	api.get.mockRejectedValueOnce(new Error('offline'));
	render(ApprovalsWaiting);
	expect(await screen.findByRole('button', { name: 'Try again' })).toBeInTheDocument();
});
