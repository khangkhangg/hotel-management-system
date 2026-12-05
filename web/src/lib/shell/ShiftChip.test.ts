import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import ShiftChip from './ShiftChip.svelte';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, post }, errorText: (e: unknown) => String(e) }));

const me = (shift: object | null) => ({ timeZone: 'Asia/Ho_Chi_Minh', today: '2026-11-27', shift, autoClosed: null });
const open = (onBreak = false) => ({ id: 's', startedAt: '2026-11-27T00:58:00Z', plannedEnd: '2026-11-27T09:00:00Z', onBreak, breakSeconds: 0, canUndo: false });

beforeEach(() => { get.mockReset(); post.mockReset(); post.mockResolvedValue({}); });

test('on shift: the chip says since when, and its popover starts a break or clocks out', async () => {
	get.mockResolvedValue(me(open()));
	render(ShiftChip);
	await fireEvent.click(await screen.findByRole('button', { name: 'On shift since 07:58' }));
	expect(screen.getByRole('button', { name: 'Clock out' })).toBeInTheDocument();
	get.mockResolvedValue(me(open(true)));
	await fireEvent.click(screen.getByRole('button', { name: 'Take a break' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/duty/break/start'));
	expect(await screen.findByRole('button', { name: 'On break' })).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'On break' }));
	await fireEvent.click(screen.getByRole('button', { name: 'End break' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/duty/break/end'));
});

test('not clocked in: the popover only reads, the header never clocks anyone in', async () => {
	get.mockResolvedValue(me(null));
	render(ShiftChip);
	await fireEvent.click(await screen.findByRole('button', { name: 'Not clocked in' }));
	expect(screen.getByText('Clock in at the desk kiosk or on your own phone.')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: /clock in$/i })).toBeNull();
});

test('a clock in or out made on the shift page updates the chip without waiting a minute', async () => {
	get.mockResolvedValue(me(null));
	render(ShiftChip);
	await screen.findByRole('button', { name: 'Not clocked in' });
	get.mockResolvedValue(me(open()));
	window.dispatchEvent(new Event('duty:changed'));
	expect(await screen.findByRole('button', { name: 'On shift since 07:58' })).toBeInTheDocument();
});
