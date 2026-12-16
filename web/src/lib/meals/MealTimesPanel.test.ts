import { render, screen, fireEvent, waitFor, within } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import MealTimesPanel from './MealTimesPanel.svelte';

const get = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, put }, errorText: (e: unknown) => String(e) }));

const values = {
	slots: [
		{ slot: 'breakfast', from: '06:30', to: '10:00', cutoffHours: null },
		{ slot: 'lunch', from: '11:30', to: '14:00', cutoffHours: 3 },
		{ slot: 'dinner', from: '18:00', to: '21:30', cutoffHours: 3 }
	],
	marketDays: [],
	lateChargePercent: 100,
	kitchenNames: ['Hoa'],
	onlineOffers: false, onlineOrders: false, deskAcceptsRequests: false, showUpPercent: 0, spareMarginPercent: 0, forecastWalkIns: false
};
const reply = (saved: boolean) => ({ saved, pack: 'Generic', values: structuredClone(values) });

const dishPart = (dishId: string, name: string) => ({ dishId, name });
const packages = [{ id: 'p1', name: 'Hotel breakfast', parts: [dishPart('eggs', 'Eggs and bread'), dishPart('pho', 'Pho bo')] }];
let plans: { plans: string[]; links: object[] };
const answer = (settings: object) => async (url: string) =>
	url === '/api/meals/settings' ? settings : url === '/api/meals/packages' ? packages : structuredClone(plans);

beforeEach(() => {
	plans = { plans: [], links: [] };
	get.mockReset().mockImplementation(answer(reply(false)));
	put.mockReset().mockResolvedValue(undefined);
});

test('Included meals links a meal plan to a package and its default dish', async () => {
	plans = { plans: ['Breakfast included'], links: [] };
	render(MealTimesPanel, { open: true });
	const block = await screen.findByRole('group', { name: 'Breakfast included' });
	await fireEvent.change(within(block).getByLabelText('Package'), { target: { value: 'p1' } });
	await fireEvent.change(within(block).getByLabelText('Default dish'), { target: { value: 'pho' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save meal times' }));
	await waitFor(() =>
		expect(put).toHaveBeenCalledWith('/api/meals/plan-packages', { links: [{ mealPlan: 'Breakfast included', packageId: 'p1', dishId: 'pho' }] })
	);
});

test('unsaved meal times say Not saved yet', async () => {
	render(MealTimesPanel, { open: true });
	expect(await screen.findByText('Not saved yet')).toBeInTheDocument();
});

test('saved meal times do not say Not saved yet', async () => {
	get.mockImplementation(answer(reply(true)));
	render(MealTimesPanel, { open: true });
	await screen.findByRole('group', { name: 'Lunch' });
	expect(screen.queryByText('Not saved yet')).toBeNull();
});

test('saving sends the times, market days and charge', async () => {
	render(MealTimesPanel, { open: true });
	const lunch = await screen.findByRole('group', { name: 'Lunch' });
	await fireEvent.input(within(lunch).getByLabelText('From'), { target: { value: '12:00' } });
	await fireEvent.change(within(lunch).getByLabelText('Ordering closes'), { target: { value: '' } });
	await fireEvent.click(screen.getByLabelText('Mon'));
	await fireEvent.input(screen.getByLabelText('Late cancel or no-show charge, % of the price'), { target: { value: '50' } });
	await fireEvent.input(screen.getByLabelText('Kitchen names, separated by commas'), { target: { value: 'Hoa, Minh, ' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save meal times' }));
	await waitFor(() =>
		expect(put).toHaveBeenCalledWith('/api/meals/settings', {
			slots: [values.slots[0], { slot: 'lunch', from: '12:00', to: '14:00', cutoffHours: null }, values.slots[2]],
			marketDays: [1],
			lateChargePercent: 50,
			kitchenNames: ['Hoa', 'Minh'],
			onlineOffers: false, onlineOrders: false, deskAcceptsRequests: false, showUpPercent: 100, spareMarginPercent: 0, forecastWalkIns: false
		})
	);
});

test('the owner turns room offers on for online booking', async () => {
	render(MealTimesPanel, { open: true });
	const box = await screen.findByRole('checkbox', { name: 'Sell room offers on the booking page' });
	expect(box).not.toBeChecked();
	await fireEvent.click(box);
	await fireEvent.click(screen.getByRole('button', { name: 'Save meal times' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/meals/settings', expect.objectContaining({ onlineOffers: true })));
});

test('a failed load can be tried again', async () => {
	get.mockRejectedValueOnce(new Error('offline'));
	render(MealTimesPanel, { open: true });
	await fireEvent.click(await screen.findByRole('button', { name: 'Try again' }));
	expect(await screen.findByRole('group', { name: 'Lunch' })).toBeInTheDocument();
});

test('guest ordering and desk answers are turned on together', async () => {
	render(MealTimesPanel, { open: true });
	await fireEvent.click(await screen.findByLabelText('Guests order meals on their manage page'));
	await fireEvent.click(screen.getByLabelText('Front desk can accept guest requests'));
	await fireEvent.click(screen.getByRole('button', { name: 'Save meal times' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/meals/settings', expect.objectContaining({ onlineOrders: true, deskAcceptsRequests: true })));
});

test('the owner sets the show-up estimate, the spare margin and the walk-ins for the forecast', async () => {
	render(MealTimesPanel, { open: true });
	const forecast = await screen.findByRole('group', { name: 'Forecast' });
	expect(within(forecast).getByLabelText('Expected to eat, %')).toHaveValue('100');
	await fireEvent.input(within(forecast).getByLabelText('Expected to eat, %'), { target: { value: '70' } });
	await fireEvent.input(within(forecast).getByLabelText('Spare margin, %'), { target: { value: '10' } });
	await fireEvent.click(within(forecast).getByLabelText('Add the usual walk-ins to the booked list'));
	await fireEvent.click(screen.getByRole('button', { name: 'Save meal times' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/meals/settings', expect.objectContaining({ showUpPercent: 70, spareMarginPercent: 10, forecastWalkIns: true })));
});

test('the walk-in toggle says what it needs before the line shows', async () => {
	render(MealTimesPanel, { open: true });
	expect(await screen.findByText('Shows after the kitchen has closed at least 2 of the same weekday.')).toBeInTheDocument();
});
