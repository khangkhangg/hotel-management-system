import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import ReservationPanel from './ReservationPanel.svelte';
import { session } from '#lib/session.svelte.ts';
import BookingDialog from './BookingDialog.svelte';
import { connection } from '#lib/shell/connection.svelte.ts';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (real) => ({ ...(await real<typeof import('#lib/api.ts')>()), api: { get, post } }));

const day = (plus: number) => new Date(Date.now() + plus * 86400000).toISOString().slice(0, 10);
const stay = (source: string, roomId: string | null = null) => ({
	id: 'r1', code: 'ABC12345', status: 'confirmed', total: 24000, currency: 'USD', source, createdAt: '2026-11-20T00:00:00Z',
	guest: { id: 'g1', name: 'Rosa Lima' },
	rooms: [{ id: 'rr1', roomTypeId: 't1', roomTypeName: 'Deluxe', roomId, roomNumber: roomId ? '205' : null, ratePlanId: 'p', from: day(0), to: day(2), adults: 2, children: 0, nights: [{}, {}] }]
});
const rooms = [
	{ id: 'a', number: '205', floor: 2, status: 'dirty', roomTypeId: 't1', roomTypeName: 'Deluxe' },
	{ id: 'b', number: '111', floor: 1, status: 'clean', roomTypeId: 't1', roomTypeName: 'Deluxe' }
];
function serve(res: ReturnType<typeof stay>) {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/reservations/r1') return res;
		if (path.endsWith('/folio')) return { folioId: 'f1', currency: 'USD', lines: [], payments: [], total: 24000, paid: 24000, refunded: 0, balance: 0 };
		if (path === '/api/rooms') return rooms;
		if (path.includes('/free-rooms')) return [{ id: 'b', number: '111' }];
		if (path.endsWith('/cancel-preview')) return { free: true, what: '', fee: 0, paid: 0, owed: 0, refund: 0 };
		if (path.endsWith('/cancel-risk')) return { level: 'low', reasons: [] };
		if (path.endsWith('/thread')) return { pinned: [], items: [] };
		return [];
	});
}

beforeEach(() => { get.mockReset(); post.mockReset(); post.mockResolvedValue({ total: 1, previousTotal: 1 }); connection.online = true; });

test('offline: the panel says so and its main action waits', async () => {
	serve(stay('direct', 'a'));
	connection.online = false;
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	expect(await screen.findByText('No connection. You can act on this booking when you are back online.')).toBeInTheDocument();
	expect(await screen.findByRole('button', { name: 'Check in' })).toBeDisabled();
});

test('an arrival whose room is not ready is offered a clean one', async () => {
	serve(stay('direct', 'a'));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	expect(await screen.findByText('Room 205 is not ready. Room 111 is clean and free.')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Move to 111' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/reservations/r1/reschedule', expect.objectContaining({ roomId: 'b', reservationRoomId: 'rr1' })));
});

test('cancelling a booking-site booking says the site cancels it', async () => {
	serve(stay('booking_com'));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'More actions' }));
	await fireEvent.click(screen.getByRole('menuitem', { name: 'Cancel booking' }));
	expect(await screen.findByText('Booking.com cancels the booking itself. Any fee is theirs, and you cannot charge it here.')).toBeInTheDocument();
	expect(screen.getByRole('button', { name: 'Mark as cancelled' })).toBeInTheDocument();
});

test('New booking offers the details of a returning guest', async () => {
	get.mockImplementation(async (path: string) => (path.startsWith('/api/guests') ? [{ id: 'g', name: 'Liam Chen', email: 'liam@example.com', phone: '+84 1', stays: 2 }] : []));
	render(BookingDialog, { open: true, from: day(0), onsaved: vi.fn() });
	await fireEvent.input(screen.getByLabelText('Guest name'), { target: { value: 'Liam' } });
	expect(await screen.findByText('Returning guest: Liam Chen, 2 stays.')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Use these details' }));
	expect(screen.getByLabelText('Email')).toHaveValue('liam@example.com');
	expect(screen.queryByRole('button', { name: 'Use these details' })).toBeNull();
});

test('a cancelled booking with a refund waiting says so and keeps no room', async () => {
	session.current = { user: { id: 'u', name: 'Lan', email: 'l@x' }, organization: { id: 'o', name: 'S' }, memberships: [{ propertyId: '', propertyName: '', role: 'front_desk' }], viewAs: '' };
	get.mockImplementation(async (path: string) => {
		if (path === '/api/reservations/r1') return { ...stay('direct', '205'), status: 'cancelled' };
		if (path.endsWith('/folio')) return { folioId: 'f1', currency: 'USD', lines: [], payments: [{ id: 'p1', method: 'cash', amount: 20000, refunds: [{ id: 'x1', amount: 20000, status: 'pending' }] }], total: 0, paid: 20000, refunded: 0, balance: -20000 };
		if (path === '/api/rooms') return rooms;
		if (path.includes('/free-rooms')) return [];
		if (path.endsWith('/meals')) return { from: '2027-01-10', to: '2027-01-12', orders: [] };
		if (path.endsWith('/thread')) return { pinned: [], items: [] };
		return [];
	});
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	expect(await screen.findByText(/waiting for approval/)).toBeInTheDocument();
	expect(screen.queryByText('Room 205')).toBeNull();
});
