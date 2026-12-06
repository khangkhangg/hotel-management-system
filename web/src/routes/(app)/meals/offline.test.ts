import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import { ApiError } from '#lib/api.ts';
import { loadQueue } from '#lib/housekeeping/queue.ts';
import { keepMeal } from '#lib/meals/offline.ts';
import { connection } from '#lib/shell/connection.svelte.ts';
import Page from './+page.svelte';

const api = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), put: vi.fn(), patch: vi.fn() }));
const session = vi.hoisted(() => ({ effectiveRole: 'kitchen', timeZone: 'UTC', today: '2026-12-01', activeProperty: 'p1', current: { user: { id: 'u1' } } }));
vi.mock('#lib/api.ts', async (real) => ({ ...(await real<object>()), api }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));

const meal = {
	date: '2026-12-01', slot: 'breakfast', from: '06:30', to: '10:00', asOf: '2026-12-01T06:10:00Z', total: 2, included: 2, ordered: 0, waiting: 0,
	dishes: [{ id: 'eggs', name: 'Eggs and bread', allergens: [], allergensRecorded: true, included: 2, ordered: 0, waiting: 0, rooms: [] }],
	allergies: [], notAsked: [], asked: 2, changes: [], next: null, closed: null,
	serving: [{ stay: 's1', room: '205', status: 'waiting', by: '', notAsked: 0, allergies: [], dishes: [{ id: 'eggs', name: 'Eggs and bread', portions: 2, served: 0 }] }]
};
const down = () => Promise.reject(new TypeError('Failed to fetch'));

beforeEach(() => {
	localStorage.clear();
	api.get.mockReset().mockImplementation(down);
	api.post.mockReset().mockImplementation(down);
	connection.online = true;
});

test('a loaded meal is shown again without a connection, with its time and no closing', async () => {
	api.get.mockImplementationOnce(async () => structuredClone(meal));
	const first = render(Page);
	await screen.findByText('Breakfast, 2 portions');
	expect(screen.queryByText(/Offline\./)).toBeNull();
	first.unmount();
	render(Page);
	expect(await screen.findByText('Offline. Counts and allergies as of Dec 1, 6:10 AM.')).toBeInTheDocument();
	expect(screen.getByText('Newer orders and allergies are not shown.')).toBeInTheDocument();
	expect(screen.getByRole('button', { name: 'Close meal' })).toBeDisabled();
	expect(screen.getByText('Saving is off without a connection, so you cannot close the meal. Reconnect first.')).toBeInTheDocument();
});

test('a meal that was never loaded is not opened offline, and the shown one stays', async () => {
	keepMeal('u1', 'p1', structuredClone(meal) as never);
	render(Page);
	await screen.findByText(/Offline\./);
	await fireEvent.click(screen.getByRole('button', { name: 'Next day' }));
	expect(screen.getByText('That meal is not saved on this device. Reconnect to see it.')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Lunch' }));
	expect(screen.getByText('Breakfast, 2 portions')).toBeInTheDocument();
	expect(screen.getByRole('button', { name: 'Breakfast' })).toHaveAttribute('aria-pressed', 'true');
});

test('a served tick is kept offline and sent when the connection is back', async () => {
	keepMeal('u1', 'p1', structuredClone(meal) as never);
	const stop = connection.start('u1');
	render(Page);
	await screen.findByText(/Offline\./);
	await fireEvent.click(screen.getByRole('button', { name: 'Serve' }));
	expect(screen.getByRole('button', { name: 'No-show 205' })).toBeDisabled();
	await fireEvent.click(screen.getByRole('button', { name: 'Served 2 205' }));
	expect(await screen.findByText('2 of 2 served')).toBeInTheDocument();
	expect(loadQueue('u1')).toHaveLength(1);
	await fireEvent.click(screen.getByRole('button', { name: /Served 1 room/ }));
	expect(screen.getByText('Kept here')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Undo 205' })).toBeNull();

	api.get.mockImplementation(async () => structuredClone(meal));
	api.post.mockImplementation(async () => undefined);
	window.dispatchEvent(new Event('online'));
	await waitFor(() => expect(loadQueue('u1')).toHaveLength(0));
	const [first] = api.post.mock.calls;
	expect(api.post).toHaveBeenLastCalledWith('/api/meals/serve', { date: '2026-12-01', slot: 'breakfast', stay: 's1', room: '205' }, first[2]);
	await waitFor(() => expect(screen.queryByText(/Offline\./)).toBeNull());
	stop();
});

test('a refusal from the server never shows the kept copy', async () => {
	keepMeal('u1', 'p1', structuredClone(meal) as never);
	api.get.mockImplementation(() => Promise.reject(new ApiError(403, 'no_access', 'You cannot open this.')));
	render(Page);
	await screen.findByRole('button', { name: 'Try again' });
	expect(screen.queryByText('Breakfast, 2 portions')).toBeNull();
});
