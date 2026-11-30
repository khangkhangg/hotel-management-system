import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import LateFeeRequests from './LateFeeRequests.svelte';

const api = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api }));

const row = { id: 'w1', reservationId: 'r1', guest: 'Hugo Tran', room: '210', amount: 2500, reason: 'Bank was closed', askedBy: 'Mai Pham', currency: 'USD' };
beforeEach(() => {
	api.get.mockReset().mockResolvedValue({ rows: [row], canDecide: true });
	api.post.mockReset().mockResolvedValue(undefined);
});

test('the one who may waive decides in one click', async () => {
	render(LateFeeRequests);
	await fireEvent.click(await screen.findByRole('button', { name: /^Waive \$25\.00 ?Hugo Tran$/ }));
	await waitFor(() => expect(api.post).toHaveBeenCalledWith('/api/late-fee-waivers/w1/approve'));
});

test('someone who may not waive sees nothing', async () => {
	api.get.mockResolvedValue({ rows: [row], canDecide: false });
	render(LateFeeRequests);
	await waitFor(() => expect(api.get).toHaveBeenCalled());
	expect(screen.queryByRole('button')).toBeNull();
});
