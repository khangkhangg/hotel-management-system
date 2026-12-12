import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { toasts } from '#lib/ui/toast.svelte.ts';
import { applyLocale, dictionaries } from '#lib/i18n.ts';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
const patch = vi.hoisted(() => vi.fn());
const session = vi.hoisted(() => ({ today: '2026-11-27', effectiveRole: 'housekeeping', current: { user: { id: 'u' } }, timeZone: 'UTC' }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post, patch } }));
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
	// in the table it sits in the wide room type column, not the narrow room number one
	expect(screen.getByRole('cell', { name: /Studio/ })).toHaveTextContent('Stay-over clean');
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

test('a new room type carries its bed, size, guests and amenities, then shows in the list with a toast', async () => {
	session.effectiveRole = 'owner';
	let types: unknown[] = [];
	get.mockImplementation(async (path: string) => (path === '/api/room-types' ? types : path === '/api/team/plan' ? null : []));
	post.mockImplementation(async () => {
		types = [{ id: 't', name: 'Deluxe', baseGuests: 2, maxGuests: 3, rooms: 0, beds: '1 king bed', sizeM2: 30, amenities: ['Wi-Fi'] }];
		return { id: 't' };
	});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Add room type' }));
	await fireEvent.input(screen.getByLabelText('Room type name'), { target: { value: 'Deluxe' } });
	await fireEvent.input(screen.getByLabelText('Bed type'), { target: { value: '1 king bed' } });
	await fireEvent.input(screen.getByLabelText('Size in square metres'), { target: { value: '30' } });
	await fireEvent.click(screen.getByLabelText('Wi-Fi'));
	await fireEvent.submit(document.getElementById('type-form')!);
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/room-types', expect.objectContaining({ name: 'Deluxe', beds: '1 king bed', sizeM2: 30, amenities: ['Wi-Fi'] })));
	expect(await screen.findByText('1 king bed, 30 m², up to 3 guests')).toBeInTheDocument();
	await waitFor(() => expect(toasts.items.map((x) => x.message)).toContain('Room type Deluxe added.'));
	session.effectiveRole = 'housekeeping';
});

test('room type amenities are named in the staff language but saved under their stable name', async () => {
	session.effectiveRole = 'owner';
	dictionaries.vi = { 'rooms.amenity.air_conditioning': 'May lanh' };
	applyLocale('vi');
	get.mockImplementation(async (path: string) => (path === '/api/room-types' ? [{ id: 't', name: 'Deluxe', baseGuests: 2, maxGuests: 3, rooms: 2, beds: '', sizeM2: 0, amenities: ['Air conditioning', 'Rooftop bar'] }] : path === '/api/team/plan' ? null : []));
	patch.mockResolvedValue(undefined);
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: /Deluxe/ }));
	expect(screen.getByLabelText('May lanh')).toBeChecked();
	expect(screen.getByLabelText('Rooftop bar')).toBeChecked(); // an extra the owner typed before stays as it is
	await fireEvent.submit(document.getElementById('type-form')!);
	await waitFor(() => expect(patch).toHaveBeenCalledWith('/api/room-types/t', expect.objectContaining({ amenities: ['Air conditioning', 'Rooftop bar'] })));
	delete dictionaries.vi;
	applyLocale('en');
	session.effectiveRole = 'housekeeping';
});

test('an owner can change a room type, and set its prices from the same row', async () => {
	session.effectiveRole = 'owner';
	get.mockImplementation(async (path: string) => (path === '/api/room-types' ? [{ id: 't', name: 'Deluxe', baseGuests: 2, maxGuests: 3, rooms: 2, beds: '', sizeM2: 0, amenities: [] }] : path === '/api/team/plan' ? null : []));
	patch.mockResolvedValue(undefined);
	render(Page);
	expect(await screen.findByRole('link', { name: 'Set prices for Deluxe' })).toHaveAttribute('href', '/prices/rates?type=Deluxe');
	await fireEvent.click(screen.getByRole('button', { name: 'Edit Deluxe' }));
	await fireEvent.input(screen.getByLabelText('Size in square metres'), { target: { value: '28' } });
	await fireEvent.submit(document.getElementById('type-form')!);
	await waitFor(() => expect(patch).toHaveBeenCalledWith('/api/room-types/t', expect.objectContaining({ sizeM2: 28 })));
	session.effectiveRole = 'housekeeping';
});

test('Add room is never greyed out: with no room type it leads to adding one', async () => {
	session.effectiveRole = 'owner';
	get.mockImplementation(async (path: string) => (path === '/api/team/plan' ? null : []));
	render(Page);
	const add = await screen.findByRole('button', { name: 'Add room' });
	expect(add).toBeEnabled();
	await fireEvent.click(add);
	expect(await screen.findByLabelText('Room type name')).toBeInTheDocument();
	session.effectiveRole = 'housekeeping';
});
