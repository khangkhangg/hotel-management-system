import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import BookingDialog from './BookingDialog.svelte';
import { session } from '#lib/session.svelte.ts';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (real) => ({ ...(await real<typeof import('#lib/api.ts')>()), api: { get, post, put } }));

const offer = { id: 'o1', name: 'Anniversary night', ratePlanIds: ['flex'], addedPrice: 6500, priceModel: 'stay', saleFrom: '', saleTo: '', minNights: 1, onSale: true, items: [{ packageId: 'dinner', day: 'arrival', time: '19:00' }] };

beforeEach(() => {
	get.mockReset().mockImplementation(async (path: string) => {
		if (path === '/api/room-types') return [{ id: 't1', name: 'Deluxe' }];
		if (path === '/api/rate-plans') return [{ id: 'saver', roomTypeId: 't1', name: 'Saver' }, { id: 'flex', roomTypeId: 't1', name: 'Flexible' }];
		if (path.startsWith('/api/quote')) return { nights: 1, total: 8000, currency: 'USD', available: true };
		if (path === '/api/meals/offers') return { offers: [offer, { ...offer, id: 'long', name: 'Week away', minNights: 7 }, { ...offer, id: 'off', name: 'Old offer', onSale: false }] };
		if (path === '/api/meals/packages') return [{ id: 'dinner', name: 'Anniversary dinner', parts: [{ dishId: 'bass', name: 'Grilled sea bass' }, { dishId: null, name: 'Flowers' }] }];
		if (path === '/api/meals/dishes') return { dishes: [{ id: 'bass', name: 'Grilled sea bass', allergens: ['fish', 'milk'], allergensRecorded: true }], allergens: ['fish', 'milk'] };
		return [];
	});
	post.mockReset().mockResolvedValue({ id: 'r1' });
	put.mockReset().mockResolvedValue(undefined);
});

test('the desk sells a room offer on its base plan and records an allergy', async () => {
	render(BookingDialog, { open: true, from: '2030-12-05', onsaved: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'Anniversary night, $65.00 more' }));
	expect(screen.queryByRole('button', { name: /Week away|Old offer/ })).toBeNull();
	expect(screen.getByText('Anniversary dinner, on arrival: Grilled sea bass, Flowers')).toBeInTheDocument();
	expect(screen.getByText('Grilled sea bass contains Fish, Milk.')).toBeInTheDocument();
	expect(await screen.findByText('Total with Anniversary night: $145.00. Cancellation follows the Flexible plan.')).toBeInTheDocument();

	await fireEvent.click(screen.getAllByRole('button', { name: 'Has allergy' })[1]);
	await fireEvent.click(screen.getByLabelText('Milk'));
	await fireEvent.input(screen.getByLabelText('Guest name'), { target: { value: 'Ruth Cole' } });
	await waitFor(() => expect(screen.getByRole('button', { name: 'Create booking' })).toBeEnabled());
	await fireEvent.click(screen.getByRole('button', { name: 'Create booking' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/reservations/r1/diet', { people: [{ person: 2, status: 'allergens', allergens: ['milk'] }] }));
	expect(post.mock.calls[0][1].rooms[0]).toMatchObject({ roomTypeId: 't1', ratePlanId: 'flex', offerId: 'o1' });
});

test('an offer inside its notice asks for a reason and sends it', async () => {
	const { ApiError } = await import('#lib/api.ts');
	post.mockRejectedValueOnce(new ApiError(400, 'late', 'This needs 48 hours notice. Give a reason to add it anyway.'));
	render(BookingDialog, { open: true, from: '2030-12-05', onsaved: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'Anniversary night, $65.00 more' }));
	await fireEvent.input(screen.getByLabelText('Guest name'), { target: { value: 'Ruth Cole' } });
	await waitFor(() => expect(screen.getByRole('button', { name: 'Create booking' })).toBeEnabled());
	await fireEvent.click(screen.getByRole('button', { name: 'Create booking' }));
	await fireEvent.input(await screen.findByLabelText('Reason for the late order'), { target: { value: 'Asked on the phone' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Create booking' }));
	await waitFor(() => expect(post).toHaveBeenCalledTimes(2));
	expect(post.mock.calls[1][1].rooms[0]).toMatchObject({ offerId: 'o1', lateReason: 'Asked on the phone' });
});

test('a guest at the desk gets two footer buttons; the close button does the cancelling', () => {
	render(BookingDialog, { open: true, from: session.today, onsaved: vi.fn() });
	expect(screen.getByRole('button', { name: 'Book and check in' })).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Cancel' })).toBeNull();
});
