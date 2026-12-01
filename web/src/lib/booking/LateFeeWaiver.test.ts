import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import LateFeeWaiver from './LateFeeWaiver.svelte';

const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { post } }));

const month = { id: 'm1', status: 'open' as const, owed: 142500, lateFee: 2500, waiverId: null as string | null, waiverMine: false };
const show = (extra: Partial<typeof month> = {}, canWaive = false) => {
	const onchange = vi.fn();
	render(LateFeeWaiver, { month: { ...month, ...extra }, currency: 'USD', canWaive, onchange });
	return onchange;
};
beforeEach(() => post.mockReset().mockResolvedValue({}));

test('the desk asks the owner to waive a late fee, with a reason', async () => {
	const onchange = show();
	expect(screen.getByText('includes $25.00 late fee')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Ask the owner' }));
	const dialog = within(screen.getByRole('dialog', { name: 'Ask the owner to waive $25.00' }));
	await fireEvent.input(dialog.getByLabelText('Reason'), { target: { value: 'Bank was closed' } });
	await fireEvent.click(dialog.getByRole('button', { name: 'Send request' }));
	await waitFor(() => expect(onchange).toHaveBeenCalled());
	expect(post).toHaveBeenCalledWith('/api/billing-periods/m1/late-fee/waiver', { reason: 'Bank was closed' });
});

test('the one who asked can withdraw the request, others only see it waits', async () => {
	const onchange = show({ waiverId: 'w1', waiverMine: true });
	expect(screen.getByText('Waiver waiting')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Ask the owner' })).toBeNull();
	await fireEvent.click(screen.getByRole('button', { name: 'Withdraw request' }));
	await waitFor(() => expect(onchange).toHaveBeenCalled());
	expect(post).toHaveBeenCalledWith('/api/late-fee-waivers/w1/withdraw');
});

test('someone else’s request has no withdraw, and a paid or fee free month shows nothing', () => {
	show({ waiverId: 'w1' });
	expect(screen.queryByRole('button')).toBeNull();
	show({ owed: 0 });
	show({ lateFee: 0 });
	expect(screen.getAllByText('includes $25.00 late fee')).toHaveLength(1);
});

test('a role that may waive waives at once', () => {
	show({}, true);
	expect(screen.getByRole('button', { name: 'Waive late fee' })).toBeInTheDocument();
});
