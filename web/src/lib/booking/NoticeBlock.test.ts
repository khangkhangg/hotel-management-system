import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import NoticeBlock from './NoticeBlock.svelte';

const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { post } }));

const cost = { moveOut: '2026-12-26', previousMoveOut: '2027-02-15', total: 163290, previousTotal: 420000, balance: 163290, currency: 'USD' };
beforeEach(() => post.mockReset().mockResolvedValue(cost));

test('the cost is shown before the notice is given, and giving it asks once more', async () => {
	const onchange = vi.fn();
	render(NoticeBlock, { id: 'r1', onchange });
	await fireEvent.click(screen.getByRole('button', { name: 'See the cost' }));
	expect(post).toHaveBeenLastCalledWith('/api/reservations/r1/long-stay/notice', { moveOut: '', preview: true });
	expect(await screen.findByText(/Stay total \$1,632\.90 instead of \$4,200\.00/)).toBeTruthy();
	expect((screen.getByLabelText('Move out date') as HTMLInputElement).value).toBe('2026-12-26');

	await fireEvent.click(screen.getByRole('button', { name: 'Give notice' }));
	const dialog = within(screen.getByRole('dialog', { name: /End the stay on/ }));
	expect(post).toHaveBeenCalledTimes(1);
	await fireEvent.click(dialog.getByRole('button', { name: 'Give notice' }));
	await waitFor(() => expect(onchange).toHaveBeenCalled());
	expect(post).toHaveBeenLastCalledWith('/api/reservations/r1/long-stay/notice', { moveOut: '2026-12-26', preview: false });
});
