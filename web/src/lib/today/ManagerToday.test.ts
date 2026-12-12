import { fireEvent, render, screen, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import ManagerToday from './ManagerToday.svelte';
import { session } from '#lib/session.svelte.ts';

const post = vi.hoisted(() => vi.fn(async () => ({})));
const fix = { shiftId: 's1', name: 'Mai', startedAt: '2026-12-11T15:00:00Z', endedAt: '2026-12-12T00:03:00Z', suggestedEnd: null };
vi.mock('#lib/api.ts', () => ({ api: { get: vi.fn(async (path: string) => (path === '/api/duty/fixes' ? [fix] : [])), post, patch: vi.fn() }, errorText: (e: unknown) => String(e) }));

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
