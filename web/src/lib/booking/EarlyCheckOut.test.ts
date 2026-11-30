import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import EarlyCheckOut from './EarlyCheckOut.svelte';

const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { post } }));

const cost = { early: true, rentTo: '2026-12-29', total: 168000, previousTotal: 280000, balance: 168000, currency: 'USD' };
const sooner = { ...cost, rentTo: '2026-11-28', total: 23335, balance: 23335 };
const props = (manager: boolean) => ({ id: 'r1', cost, manager, onclose: vi.fn(), ondone: vi.fn() });
beforeEach(() => {
	post.mockReset().mockImplementation(async (_: string, body: { preview?: boolean }) => (body.preview ? sooner : undefined));
});

test('the desk sees how far rent runs and confirms', async () => {
	const p = props(false);
	render(EarlyCheckOut, p);
	expect(screen.getByText('Rent runs to Dec 29. Stay total $1,680.00 instead of $2,800.00. Still to pay $1,680.00.')).toBeTruthy();
	expect(screen.queryByLabelText('Reason to end rent today')).toBeNull();
	await fireEvent.click(screen.getByRole('button', { name: 'Check out' }));
	await waitFor(() => expect(p.ondone).toHaveBeenCalled());
	expect(post).toHaveBeenCalledWith('/api/reservations/r1/check-out', { confirm: true });
});

test('a manager sees the cost of ending rent today and must give a reason', async () => {
	render(EarlyCheckOut, props(true));
	expect(await screen.findByText(/With a reason, rent ends Nov 28\. Stay total \$233\.35/)).toBeTruthy();
	const stop = screen.getByRole('button', { name: 'Check out, end rent today' }) as HTMLButtonElement;
	expect(stop.disabled).toBe(true);
	await fireEvent.input(screen.getByLabelText('Reason to end rent today'), { target: { value: 'Flat flooded' } });
	await fireEvent.click(stop);
	await waitFor(() => expect(post).toHaveBeenLastCalledWith('/api/reservations/r1/check-out', { confirm: true, reason: 'Flat flooded' }));
});
