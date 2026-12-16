import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import { ApiError } from '#lib/api.ts';
import MealsBlock from './MealsBlock.svelte';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post, put } }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { today: '2026-11-30' } }));

const part = (dishId: string, name: string, isDefault: boolean) => ({ dishId, name, quantity: 1, day: 'chosen', choice: 1, isDefault, priceShare: 100, vatPercent: null });
const brekky = { id: 'brekky', name: 'Hotel breakfast', priceModel: 'order', price: 800, active: true, mealSlot: 'breakfast', parts: [part('eggs', 'Eggs and bread', true), part('pho', 'Pho bo', false)] };
const dishes = [
	{ id: 'eggs', name: 'Eggs and bread', allergens: ['eggs', 'milk'], allergensRecorded: true },
	{ id: 'pho', name: 'Pho bo', allergens: [], allergensRecorded: true }
];
let lateNow = false;
let meals: { from: string; to: string; orders: unknown[]; diet?: unknown[]; conflicts?: unknown[]; allergens?: string[]; included?: string[] };

beforeEach(() => {
	lateNow = false;
	meals = { from: '2026-11-30', to: '2026-12-03', orders: [] };
	get.mockReset().mockImplementation(async (url: string) => {
		if (url.includes('/meals/late')) return { late: lateNow };
		if (url.endsWith('/meals')) return meals;
		if (url.startsWith('/api/meals/packages')) return [brekky, { ...brekky, id: 'x', name: 'Anniversary dinner', priceModel: 'included' }];
		return { dishes };
	});
	post.mockReset().mockResolvedValue({ ids: ['m1'] });
	put.mockReset().mockResolvedValue(undefined);
});

const open = (canAdd = true) => render(MealsBlock, { id: 'r1', canAdd, roomId: 'room305', roomTypeId: 'deluxe', roomNumber: '305', guests: 2, currency: 'USD' });

test('orders list their dishes, who entered them and what the guest pays', async () => {
	meals.orders = [{ date: '2026-12-01', slot: 'breakfast', packageName: 'Hotel breakfast', status: 'ordered', source: 'staff', enteredBy: 'Lan', lateReason: 'Arrived early', amount: 1600, dishes: [{ name: 'Pho bo', portions: 1 }, { name: 'Eggs and bread', portions: 1 }] }];
	open(false);
	expect(await screen.findByText('Dec 1, Breakfast')).toBeInTheDocument();
	expect(screen.getByText('Pho bo, 1 portion; Eggs and bread, 1 portion')).toBeInTheDocument();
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

const person = (n: number, status: string, allergens: string[] = []) => ({ person: n, status, allergens, confirmedBy: '', confirmedAt: null });

test('conflicts name the guest number, the dish and the allergen, and an unchecked dish says so', async () => {
	meals.diet = [person(1, 'none'), person(2, 'allergens', ['gluten'])];
	meals.conflicts = [
		{ person: 2, date: '2026-12-01', slot: 'breakfast', dishId: 'eggs', dishName: 'Eggs and bread', allergens: ['gluten'], unrecorded: false },
		{ person: 2, date: '2026-12-01', slot: 'breakfast', dishId: 'pho', dishName: 'Pho bo', allergens: [], unrecorded: true }
	];
	open(false);
	expect(await screen.findByText('Guest 2: Eggs and bread contains Gluten. Dec 1, Breakfast.')).toBeInTheDocument();
	expect(screen.getByText('Guest 2: Pho bo has no allergens recorded. Check with the kitchen. Dec 1, Breakfast.')).toBeInTheDocument();
	expect(screen.getByText(/Guest 1: None/)).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Edit Dietary needs' })).toBeNull();
});

test('an allergy is saved for 1 guest', async () => {
	meals.diet = [person(1, 'not_asked'), person(2, 'not_asked')];
	meals.allergens = ['eggs', 'gluten'];
	open();
	await fireEvent.click(await screen.findByRole('button', { name: /^Edit/ }));
	await fireEvent.click(screen.getAllByRole('button', { name: 'Has allergy' })[1]);
	await fireEvent.click(screen.getByLabelText('Gluten'));
	await fireEvent.click(screen.getByRole('button', { name: 'Save dietary needs' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/reservations/r1/diet', { people: [{ person: 2, status: 'allergens', allergens: ['gluten'] }] }));
});

test('a dish inside what the stay includes is saved as a free choice', async () => {
	meals.included = ['brekky'];
	open();
	await fireEvent.click(await screen.findByRole('button', { name: 'Add meal' }));
	await fireEvent.change(await screen.findByLabelText('Package'), { target: { value: 'brekky' } });
	expect(screen.getByLabelText('Included in the room, no charge')).toBeChecked();
	expect(screen.queryByText(/to the room 305 bill/)).toBeNull();
	await fireEvent.click(screen.getByRole('button', { name: 'Save choice' }));
	await waitFor(() => expect(post).toHaveBeenCalled());
	expect(post.mock.calls[0][1]).toMatchObject({ packageId: 'brekky', included: true });
});

const kept = { date: '2026-11-30', slot: 'breakfast', packageName: 'Hotel breakfast', status: 'cancelled', source: 'staff', enteredBy: '', lateReason: '', amount: 800, dishes: [{ name: 'Eggs and bread', portions: 1 }], orderIds: ['o1'] };

test('a charge left on a cancelled meal is reversed with a reason', async () => {
	meals.orders = [kept];
	open(false);
	await fireEvent.click(await screen.findByRole('button', { name: 'Review charge' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Reverse the charge' }));
	expect(screen.getByRole('button', { name: 'Reverse $8.00' })).toBeDisabled();
	await fireEvent.input(screen.getByLabelText('Reason, needed to reverse'), { target: { value: 'Flight cancelled' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Reverse $8.00' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/reservations/r1/meals/charge', { orderIds: ['o1'], reverse: true, reason: 'Flight cancelled' }));
});

test('keeping a charge changes nothing on the bill', async () => {
	meals.orders = [kept];
	open(false);
	await fireEvent.click(await screen.findByRole('button', { name: 'Review charge' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Keep $8.00' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/reservations/r1/meals/charge', { orderIds: ['o1'], reverse: false, reason: '' }));
});

test('a cancelled meal with nothing on the bill has no review', async () => {
	meals.orders = [{ ...kept, amount: 0 }];
	open(false);
	expect(await screen.findByText('Eggs and bread, 1 portion')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Review charge' })).toBeNull();
});

test('an ordered meal is cancelled from its row after a confirmation, every order of it', async () => {
	meals.orders = [{ date: '2026-12-01', slot: 'breakfast', packageName: 'Hotel breakfast', status: 'ordered', enteredBy: 'Lan', lateReason: '', amount: 800, dishes: [{ name: 'Eggs and bread', portions: 1 }], source: 'staff', orderIds: ['o1', 'o2'] }];
	open(false);
	await fireEvent.click(await screen.findByRole('button', { name: 'Cancel meal' }));
	expect(post).not.toHaveBeenCalled();
	await fireEvent.click(screen.getByRole('button', { name: 'Cancel order' }));
	await waitFor(() => expect(post.mock.calls.map((c) => c[0])).toEqual(['/api/meals/orders/o1/cancel', '/api/meals/orders/o2/cancel']));
});

test('a room offer meal has no cancel link, because it is part of the room', async () => {
	meals.orders = [{ date: '2026-12-01', slot: 'breakfast', packageName: 'Hotel breakfast', status: 'ordered', enteredBy: 'Lan', lateReason: '', amount: 800, dishes: [{ name: 'Eggs and bread', portions: 1 }], source: 'offer', orderIds: ['o1'] }];
	open(false);
	await screen.findByText('Dec 1, Breakfast');
	expect(screen.queryByRole('button', { name: 'Cancel meal' })).toBeNull();
});


test('a closed meal shows the reason field as soon as it is chosen, and Add waits for the reason', async () => {
	lateNow = true;
	open();
	await fireEvent.click(await screen.findByRole('button', { name: 'Add meal' }));
	await fireEvent.change(await screen.findByLabelText('Package'), { target: { value: 'brekky' } });
	expect(await screen.findByText(/Ordering has closed for this meal/)).toBeInTheDocument();
	const add = screen.getByRole('button', { name: 'Add 2 meals, $16.00' });
	expect(add).toBeDisabled();
	await fireEvent.input(screen.getByLabelText('Reason for the late order'), { target: { value: 'Arrived early' } });
	expect(add).toBeEnabled();
});

test('the add-meal form is scrolled into view when it opens', async () => {
	const scroll = vi.fn();
	Element.prototype.scrollIntoView = scroll;
	try {
		open();
		await fireEvent.click(await screen.findByRole('button', { name: 'Add meal' }));
		await waitFor(() => expect(scroll).toHaveBeenCalled());
	} finally {
		// @ts-expect-error jsdom has no scrollIntoView, so the stub is removed again
		delete Element.prototype.scrollIntoView;
	}
});
