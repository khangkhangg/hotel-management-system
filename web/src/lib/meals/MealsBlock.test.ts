import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import { ApiError } from '#lib/api.ts';
import MealsBlock from './MealsBlock.svelte';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post } }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { today: '2026-11-30' } }));

const part = (dishId: string, name: string, isDefault: boolean) => ({ dishId, name, quantity: 1, day: 'chosen', choice: 1, isDefault, priceShare: 100, vatPercent: null });
const brekky = { id: 'brekky', name: 'Hotel breakfast', priceModel: 'order', price: 800, active: true, mealSlot: 'breakfast', parts: [part('eggs', 'Eggs and bread', true), part('pho', 'Pho bo', false)] };
const dishes = [
	{ id: 'eggs', name: 'Eggs and bread', allergens: ['eggs', 'milk'], allergensRecorded: true },
	{ id: 'pho', name: 'Pho bo', allergens: [], allergensRecorded: true }
];
let meals: { from: string; to: string; orders: unknown[] };

beforeEach(() => {
	meals = { from: '2026-11-30', to: '2026-12-03', orders: [] };
	get.mockReset().mockImplementation(async (url: string) => {
		if (url.endsWith('/meals')) return meals;
		if (url.startsWith('/api/meals/packages')) return [brekky, { ...brekky, id: 'x', name: 'Anniversary dinner', priceModel: 'included' }];
		return { dishes };
	});
	post.mockReset().mockResolvedValue({ ids: ['m1'] });
});

const open = (canAdd = true) => render(MealsBlock, { id: 'r1', canAdd, roomId: 'room305', roomTypeId: 'deluxe', roomNumber: '305', guests: 2, currency: 'USD' });

test('orders list their dishes, who entered them and what the guest pays', async () => {
	meals.orders = [{ date: '2026-12-01', slot: 'breakfast', packageName: 'Hotel breakfast', status: 'ordered', source: 'staff', enteredBy: 'Lan', lateReason: 'Arrived early', amount: 1600, dishes: [{ name: 'Pho bo', portions: 1 }, { name: 'Eggs and bread', portions: 1 }] }];
	open(false);
	expect(await screen.findByText('Dec 1, Breakfast')).toBeInTheDocument();
	expect(screen.getByText('Pho bo 1, Eggs and bread 1')).toBeInTheDocument();
	expect(screen.getByText('Entered by Lan')).toBeInTheDocument();
	expect(screen.getByText('Late')).toBeInTheDocument();
	expect(screen.getByText('$16.00')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Add meal' })).toBeNull();
});

test('a package is added for tomorrow with its default dish in 3 taps', async () => {
	open();
	await fireEvent.click(await screen.findByRole('button', { name: 'Add meal' }));
	expect(get).toHaveBeenCalledWith('/api/meals/packages?room=room305');
	await fireEvent.change(await screen.findByLabelText('Package'), { target: { value: 'brekky' } });
	expect(screen.queryByRole('option', { name: /Anniversary dinner/ })).toBeNull();
	expect(screen.getByText('Allergens: Eggs, Milk')).toBeInTheDocument();
	expect(screen.getByText('Adds $16.00 to the room 305 bill.')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Add 2 meals, $16.00' }));
	await waitFor(() => expect(post).toHaveBeenCalled());
	expect(post).toHaveBeenCalledWith('/api/reservations/r1/meals', {
		packageId: 'brekky', slot: 'breakfast', dates: ['2026-12-01'], portions: 2, dishes: [{ dishId: 'eggs', portions: 2 }, { dishId: 'pho', portions: 0 }], lateReason: '', key: expect.any(String)
	});
});

test('a late order asks for a reason and sends the same key again', async () => {
	post.mockRejectedValueOnce(new ApiError(400, 'late', 'Ordering has closed for this meal.'));
	open();
	await fireEvent.click(await screen.findByRole('button', { name: 'Add meal' }));
	await fireEvent.change(await screen.findByLabelText('Package'), { target: { value: 'brekky' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Add 2 meals, $16.00' }));
	await fireEvent.input(await screen.findByLabelText('Reason for the late order'), { target: { value: 'Arrived early' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Add 2 meals, $16.00' }));
	await waitFor(() => expect(post).toHaveBeenCalledTimes(2));
	expect(post.mock.calls[1][1]).toMatchObject({ lateReason: 'Arrived early', key: post.mock.calls[0][1].key });
});

test('a failed load offers Try again', async () => {
	get.mockRejectedValueOnce(new Error('down'));
	open();
	await fireEvent.click(await screen.findByRole('button', { name: 'Try again' }));
	expect(await screen.findByText('No meals ordered.')).toBeInTheDocument();
});
