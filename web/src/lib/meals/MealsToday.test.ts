import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import MealsToday from './MealsToday.svelte';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post } }));

const dinner = { reservationId: 'r', packageId: 'p', date: '2026-12-01', name: 'Anniversary dinner', time: '19:00', room: '202', guest: 'Ruth Cole', setupNote: 'Set up before 18:00.', owner: 'Lan', done: false };

beforeEach(() => {
	get.mockReset().mockResolvedValue({ portions: [{ slot: 'breakfast', portions: 12 }], occasions: [dinner] });
	post.mockReset().mockResolvedValue(undefined);
});

test('the line counts the meals and the reminder is marked done', async () => {
	render(MealsToday);
	expect(await screen.findByText('Breakfast: 12 portions')).toBeInTheDocument();
	expect(screen.getByRole('link', { name: 'Open Meals' })).toHaveAttribute('href', '/meals');
	expect(screen.getByText('Reminder for Lan: 202, Ruth Cole, Anniversary dinner at 19:00')).toBeInTheDocument();
	expect(screen.getByText('Set up before 18:00.')).toBeInTheDocument();
	get.mockResolvedValue({ portions: [], occasions: [{ ...dinner, done: true }] });
	await fireEvent.click(screen.getByRole('button', { name: /^Done ?202$/ }));
	await waitFor(() => expect(screen.queryByText(/Reminder for/)).not.toBeInTheDocument());
	expect(post).toHaveBeenCalledWith('/api/meals/occasions/done', { reservationId: 'r', packageId: 'p', date: '2026-12-01' });
});

test('a day with no meals adds nothing to Today', async () => {
	get.mockResolvedValue({ portions: [], occasions: [] });
	render(MealsToday);
	await waitFor(() => expect(get).toHaveBeenCalled());
	expect(screen.queryByText('Meals today')).not.toBeInTheDocument();
});

test('a failed load offers Retry', async () => {
	get.mockRejectedValueOnce(new Error('offline'));
	render(MealsToday);
	await fireEvent.click(await screen.findByRole('button', { name: 'Try again' }));
	expect(await screen.findByText('Meals today')).toBeInTheDocument();
});
