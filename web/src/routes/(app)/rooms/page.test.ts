import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const session = vi.hoisted(() => ({ today: '2026-11-27', effectiveRole: 'housekeeping', current: { user: { id: 'u' } }, timeZone: 'UTC' }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get } }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

test('empty rooms do not tell the front desk to add them', async () => {
	session.effectiveRole = 'front_desk';
	get.mockImplementation(async () => []);
	render(Page);
	expect(await screen.findByText('A manager or the owner adds the rooms.')).toBeInTheDocument();
	session.effectiveRole = 'housekeeping';
});

test('the card of a room whose guest is still in says when they leave', async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/rooms') return [{ id: 'r', number: '112', floor: 1, status: 'dirty', roomTypeId: 't' }];
		if (path === '/api/room-types') return [{ id: 't', name: 'Deluxe' }];
		if (path.startsWith('/api/housekeeping/tasks'))
			return [{ id: 'k', roomId: 'r', roomNumber: '112', floor: 1, roomType: 'Deluxe', kind: 'checkout', status: 'todo', roomStatus: 'dirty', assignedTo: 'u', arrivalToday: false, departureToday: true, startedAt: null, usualMinutes: 0, requests: '', occupied: true, leavesBy: '12:00', sentBack: null }];
		return [];
	});
	render(Page);
	expect(await screen.findByText('Guest still in, leaves by 12:00')).toBeInTheDocument();
});
