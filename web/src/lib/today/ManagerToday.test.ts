import { fireEvent, render, screen, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import ManagerToday from './ManagerToday.svelte';
import { session } from '#lib/session.svelte.ts';

const people = [{ id: 'u1', name: 'Tuan', role: 'housekeeping' }, { id: 'u2', name: 'Hoa', role: 'housekeeping' }];
const tasks = [{ id: 't2', roomId: 'r102', roomNumber: '102', status: 'open', roomStatus: 'dirty', assignedTo: null }];
const post = vi.hoisted(() => vi.fn(async () => ({})));
const fix = { shiftId: 's1', name: 'Mai', startedAt: '2026-12-11T15:00:00Z', endedAt: '2026-12-12T00:03:00Z', suggestedEnd: null };
vi.mock('#lib/api.ts', () => ({ api: { get: vi.fn(async (path: string) => (path === '/api/duty/fixes' ? [fix] : path === '/api/team/now' ? { today: [{ id: 'u1', status: 'on_shift' }] } : path.startsWith('/api/colleagues') ? people : path.startsWith('/api/housekeeping') ? tasks : [])), post, patch: vi.fn() }, errorText: (e: unknown) => String(e) }));

test('a wrong clock-out time can be changed, on the day after the shift started', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'manager', timeZone: 'Asia/Ho_Chi_Minh' }], viewAs: '' } as never;
	session.activeProperty = 'p';
	session.properties = [{ id: 'p', name: 'P', currency: 'VND', today: '2026-12-12', timeZone: 'Asia/Ho_Chi_Minh' }];
	render(ManagerToday, { view: { needs: [] } as never, data: { rooms: [], stays: [] } as never, today: '2026-12-12', onopen: () => {} });
	await fireEvent.click(await screen.findByRole('button', { name: /Change time/ }));
	const panel = await screen.findByRole('dialog');
	// Started 22:00 on the 11th in the hotel, so 06:30 is the 12th.
	await fireEvent.input(within(panel).getByLabelText('Clocked out at'), { target: { value: '06:30' } });
	await fireEvent.click(within(panel).getByRole('button', { name: 'Save time' }));
	expect(post).toHaveBeenCalledWith('/api/duty/shifts/s1/correct', expect.objectContaining({ endedAt: '2026-12-11T23:30:00.000Z' }));
});

test('a guest with no room is told the clean free rooms, not a dirty one, and only clocked-in staff are listed', async () => {
	const data = { stays: [], rooms: [{ id: 'r102', number: '102', status: 'dirty', roomTypeId: 't1' }, { id: 'r107', number: '107', status: 'clean', roomTypeId: 't1' }] };
	const view = { needs: [{ reservationId: 'x', guest: 'Cy Dao', reasons: [{ kind: 'no_room' }], stay: { roomId: null, roomTypeId: 't1' } }] };
	render(ManagerToday, { view: view as never, data: data as never, today: '2026-12-12', onopen: () => {} });
	expect(await screen.findByText(/Clean and free now: 107\./)).toBeTruthy();
	expect(screen.queryByText(/102 is not ready/)).toBeNull();
	expect(await screen.findByRole('heading', { name: 'Rooms and people on shift (1)' })).toBeTruthy();
	expect(screen.queryByText('Hoa')).toBeNull();
});

test('a long list of free rooms is cut to three and a count', async () => {
	const rooms = ['101', '102', '103', '104', '105'].map((number) => ({ id: number, number, status: 'clean', roomTypeId: 't1' }));
	const view = { needs: [{ reservationId: 'x', guest: 'Cy Dao', reasons: [{ kind: 'no_room' }], stay: { roomId: null, roomTypeId: 't1' } }] };
	render(ManagerToday, { view: view as never, data: { stays: [], rooms } as never, today: '2026-12-12', onopen: () => {} });
	expect(await screen.findByText(/Clean and free now: 101, 102, 103 \+2\./)).toBeTruthy();
});
