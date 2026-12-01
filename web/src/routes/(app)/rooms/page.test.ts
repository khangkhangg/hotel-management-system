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

test('a stay-over clean is named and starting it warns that the guest is still in', async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/rooms') return [{ id: 'r', number: '308', floor: 3, status: 'clean', roomTypeId: 't' }];
		if (path === '/api/room-types') return [{ id: 't', name: 'Studio' }];
		if (path.startsWith('/api/housekeeping/tasks'))
			return [{ id: 'k', roomId: 'r', roomNumber: '308', floor: 3, roomType: 'Studio', kind: 'stayover', status: 'todo', roomStatus: 'clean', assignedTo: 'u', arrivalToday: false, departureToday: false, startedAt: null, usualMinutes: 0, requests: '', occupied: false, leavesBy: '12:00', sentBack: null }];
		return [];
	});
	render(Page);
	// once on the phone card, once in the wide table
	expect(await screen.findAllByText('Stay-over clean')).toHaveLength(2);
	expect(screen.getAllByRole('button', { name: /^Start anyway ?308$/ }).length).toBeGreaterThan(0);
	expect(screen.queryByRole('button', { name: /^Start ?308$/ })).not.toBeInTheDocument();
	expect(screen.queryByText(/leaves by/)).not.toBeInTheDocument();
});

test('a room with an occasion shows when to set it up and the note', async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/rooms') return [{ id: 'r', number: '202', floor: 2, status: 'clean', roomTypeId: 't' }];
		if (path === '/api/room-types') return [{ id: 't', name: 'Deluxe' }];
		if (path === '/api/meals/setups') return [{ room: '202', time: '19:00', note: 'Anniversary, set up before 18:00.' }];
		return [];
	});
	render(Page);
	// once on the phone card, once in the wide table
	expect(await screen.findAllByText('Set up for 19:00. Anniversary, set up before 18:00.')).toHaveLength(2);
});
