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
	lateChargePercent: 100
};
const reply = (saved: boolean) => ({ saved, pack: 'Generic', values: structuredClone(values) });

beforeEach(() => {
	get.mockReset().mockResolvedValue(reply(false));
	put.mockReset().mockResolvedValue(undefined);
});

test('unsaved meal times say Not saved yet', async () => {
	render(MealTimesPanel, { open: true });
	expect(await screen.findByText('Not saved yet')).toBeInTheDocument();
});

test('saved meal times do not say Not saved yet', async () => {
	get.mockResolvedValue(reply(true));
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
	await fireEvent.click(screen.getByRole('button', { name: 'Save meal times' }));
	await waitFor(() =>
		expect(put).toHaveBeenCalledWith('/api/meals/settings', {
			slots: [values.slots[0], { slot: 'lunch', from: '12:00', to: '14:00', cutoffHours: null }, values.slots[2]],
			marketDays: [1],
			lateChargePercent: 50
		})
	);
});

test('a failed load can be tried again', async () => {
	get.mockRejectedValueOnce(new Error('offline'));
	render(MealTimesPanel, { open: true });
	await fireEvent.click(await screen.findByRole('button', { name: 'Try again' }));
	expect(await screen.findByRole('group', { name: 'Lunch' })).toBeInTheDocument();
});
