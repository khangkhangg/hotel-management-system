import { fireEvent, render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import HousekeepingToday from './HousekeepingToday.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, patch: vi.fn().mockResolvedValue({}) } }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { current: { user: { id: 'u' } } } }));

test("today's occasion set-ups show even for a room that is not mine", async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/meals/setups') return [{ room: '202', time: '19:00', note: 'Anniversary, set up before 18:00.' }];
		if (path.startsWith('/api/housekeeping/tasks')) return [];
		throw new Error('no plan');
	});
	render(HousekeepingToday, { today: '2026-12-01' });
	expect(await screen.findByText('Room 202: Set up for 19:00. Anniversary, set up before 18:00.')).toBeInTheDocument();
});

const task = (roomId: string, roomNumber: string, status: string, assignedTo: string | null) => ({ id: 't' + roomId, roomId, roomNumber, status, roomStatus: 'dirty', assignedTo, arrivalToday: false, departureToday: false, note: '' });
const serve = (tasks: unknown[]) =>
	get.mockImplementation(async (path: string) => {
		if (path.startsWith('/api/housekeeping/tasks')) return tasks;
		if (path === '/api/meals/setups') return [];
		throw new Error('no plan');
	});

test('with nothing assigned to me and room 102 still to do, it says so and links to Rooms', async () => {
	serve([task('b', '102', 'todo', null)]);
	render(HousekeepingToday, { today: '2026-12-01' });
	expect(await screen.findByText('No rooms assigned to you.')).toBeInTheDocument();
	expect(screen.getByRole('link', { name: 'Open rooms' })).toHaveAttribute('href', '/rooms');
	expect(screen.queryByText('Your rooms are done.')).toBeNull();
});

test('with nothing assigned to me and nothing left to clean, it stays "done" with no link', async () => {
	serve([task('b', '102', 'done', null)]);
	render(HousekeepingToday, { today: '2026-12-01' });
	expect(await screen.findByText('Your rooms are done.')).toBeInTheDocument();
	expect(screen.queryByRole('link', { name: 'Open rooms' })).toBeNull();
});

test('with nothing assigned to me it counts the rooms still to clean and the arrivals among them', async () => {
	serve([{ ...task('b', '102', 'todo', null), arrivalToday: true }, task('c', '103', 'todo', null), task('d', '104', 'done', null)]);
	render(HousekeepingToday, { today: '2026-12-01' });
	expect(await screen.findByText('2 rooms still to clean, 1 with an arrival today.')).toBeInTheDocument();
});

test('a room nobody has can be taken from Today, so the empty list is not a dead end', async () => {
	const { api } = await import('#lib/api.ts');
	const patch = vi.mocked(api.patch);
	serve([task('b', '102', 'todo', null), task('c', '103', 'todo', 'someone-else')]);
	render(HousekeepingToday, { today: '2026-12-01' });
	expect(screen.queryByRole('button', { name: 'Take 103' })).toBeNull();
	await fireEvent.click(await screen.findByRole('button', { name: 'Take 102' }));
	expect(patch).toHaveBeenCalledWith('/api/housekeeping/tasks/tb', { assignedTo: 'u' });
});

test('a room I started reads In progress and has no Start button', async () => {
	serve([task('a', '102', 'in_progress', 'u')]);
	render(HousekeepingToday, { today: '2026-12-01' });
	expect(await screen.findByText('In progress')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Start 102' })).toBeNull();
});

test('with a room of my own, the rooms nobody has taken stay on the list', async () => {
	serve([task('a', '102', 'todo', 'u'), task('b', '103', 'todo', null)]);
	render(HousekeepingToday, { today: '2026-12-01' });
	expect(await screen.findByRole('button', { name: 'Take 103' })).toBeInTheDocument();
	expect(screen.getByRole('link', { name: 'Open rooms' })).toBeInTheDocument();
});
