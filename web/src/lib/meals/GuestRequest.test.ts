import { render, screen, waitFor } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import GuestRequest from './GuestRequest.svelte';

const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { post } }));

test('a sold-out request is declined with a reason, or overridden with one', async () => {
	post.mockResolvedValue(undefined);
	const done = vi.fn();
	render(GuestRequest, { orderId: 'o1', who: '201', soldOut: true, ondone: done });
	const override = screen.getByRole('button', { name: 'Override and accept, 201' });
	const decline = screen.getByRole('button', { name: 'Decline, 201' });
	expect(override).toBeDisabled();
	expect(decline).toBeDisabled();
	await userEvent.type(screen.getByLabelText('Reason, needed to decline or override'), 'No fish today');
	await userEvent.click(decline);
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/meals/orders/o1/decline', { reason: 'No fish today' }));
	expect(done).toHaveBeenCalled();
});

test('a request with room left is accepted in 1 tap', async () => {
	post.mockClear().mockResolvedValue(undefined);
	render(GuestRequest, { orderId: 'o2', who: '305', soldOut: false, ondone: vi.fn() });
	await userEvent.click(screen.getByRole('button', { name: 'Accept, 305' }));
	expect(post).toHaveBeenCalledWith('/api/meals/orders/o2/accept', { reason: '' });
});
