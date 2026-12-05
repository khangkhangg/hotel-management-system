import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import LeavePanel from './LeavePanel.svelte';

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post } }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

const effect = (state: string, declineReason = '') => ({
	leave: { id: 'l1', userId: 'u', name: 'Tuan Le', firstDay: '2026-12-10', lastDay: '2026-12-10', note: '', state, coverUserId: null, coverName: '', declineReason },
	days: [],
	covers: [],
	weekMinutes: 0
});

test('declining asks for a reason first, then sends it', async () => {
	get.mockResolvedValue(effect('asked'));
	post.mockResolvedValue({});
	render(LeavePanel, { id: 'l1', ondone: () => {} });
	const decline = await screen.findByRole('button', { name: 'Decline' });
	await fireEvent.click(decline);
	expect(await screen.findByText('Say why you decline, so Tuan knows.')).toBeTruthy();
	expect(post).not.toHaveBeenCalled();
	await fireEvent.input(screen.getByLabelText(/Reason for declining/), { target: { value: 'Two people are off' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Decline' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/schedule/leave/l1/decline', { reason: 'Two people are off' }));
});

test('a declined request shows why it was declined', async () => {
	get.mockResolvedValue(effect('declined', 'Two people are off'));
	render(LeavePanel, { id: 'l1', ondone: () => {} });
	expect(await screen.findByText('Two people are off')).toBeTruthy();
});

test('a request on a day with no shift does not say approving removes a shift', async () => {
	get.mockResolvedValue(effect('asked'));
	render(LeavePanel, { id: 'l1', ondone: () => {} });
	await screen.findByRole('button', { name: 'Approve' });
	expect(screen.queryByText(/removes the shift/)).toBeNull();
	expect(screen.getByText('Approving records the days off. No shift changes.')).toBeTruthy();
});
