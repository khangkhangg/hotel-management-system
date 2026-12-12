import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import ServeView from './ServeView.svelte';
import CloseMealPanel from './CloseMealPanel.svelte';
import History from './History.svelte';
import { toasts } from '#lib/ui/toast.svelte.ts';

const api = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', () => ({ api, errorText: (e: Error) => e.message }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { today: '2026-12-01', timeZone: 'UTC' } }));

const dish = (id: string, name: string, portions: number, served = 0) => ({ id, name, portions, served });
const waiting = {
	stay: 's1', room: '205', status: 'waiting', by: '', notAsked: 0, dishes: [dish('eggs', 'Eggs and bread', 2)],
	allergies: [{ room: '205', guest: 2, allergens: ['gluten'], has: [], conflicts: [{ dish: 'Eggs and bread', allergens: ['gluten'] }], unrecorded: [], changed: false }]
};
const done = { stay: 's2', room: '102', status: 'served', by: 'Linh', notAsked: 1, dishes: [dish('pho', 'Pho bo', 1, 1)], allergies: [] };
const meal = {
	date: '2026-12-01', slot: 'breakfast', total: 3, closed: null, serving: [waiting, done],
	dishes: [
		{ id: 'pho', name: 'Pho bo', included: 1, ordered: 0 },
		{ id: 'eggs', name: 'Eggs and bread', included: 2, ordered: 0 }
	]
} as never;

beforeEach(() => {
	toasts.clear();
	api.get.mockReset();
	api.post.mockReset().mockResolvedValue(undefined);
});

test('a waiting room is ticked in 1 tap and served rooms are folded', async () => {
	const onchange = vi.fn();
	render(ServeView, { meal, onchange });
	expect(screen.getByText('1 of 3 served')).toBeInTheDocument();
	expect(screen.getByText('Waiting (1 room, 2 portions)')).toBeInTheDocument();
	expect(screen.getByText('Eggs and bread contains Gluten. Do not serve it to this guest until the front desk confirms.')).toBeInTheDocument();
	expect(screen.queryByText('Pho bo 1')).toBeNull();
	await fireEvent.click(screen.getByRole('button', { name: 'Served 2 205' }));
	expect(api.post).not.toHaveBeenCalled();
	expect(screen.getByRole('dialog', { name: 'Serve room 205 anyway?' })).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Serve anyway' }));
	await waitFor(() => expect(onchange).toHaveBeenCalled());
	expect(api.post).toHaveBeenCalledWith('/api/meals/serve', { date: '2026-12-01', slot: 'breakfast', stay: 's1', room: '205' }, expect.any(String));
	expect(toasts.items[0].message).toBe('Room 205, 2 portions served');
	toasts.items[0].undo!.run();
	expect(api.post).toHaveBeenLastCalledWith('/api/meals/undo', { date: '2026-12-01', slot: 'breakfast', stay: 's1', room: '205' });
});

test('a room with a guest not asked about allergies is served only after a confirm', async () => {
	const risky = { ...waiting, conflicts: [], allergies: [], notAsked: 2 };
	render(ServeView, { meal: Object.assign({}, meal, { serving: [risky, done] }), onchange: vi.fn() });
	await fireEvent.click(screen.getByRole('button', { name: 'Served 2 205' }));
	expect(api.post).not.toHaveBeenCalled();
	expect(screen.getByText('2 guests not asked about allergies. Ask them before you serve.')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Keep waiting' }));
	expect(api.post).not.toHaveBeenCalled();
});

test('part served, no-show and undo send what was chosen', async () => {
	render(ServeView, { meal, onchange: vi.fn() });
	await fireEvent.click(screen.getByRole('button', { name: 'Part served 205' }));
	await fireEvent.input(screen.getByLabelText('Eggs and bread'), { target: { value: '1' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save served' }));
	expect(api.post).toHaveBeenLastCalledWith('/api/meals/serve', { date: '2026-12-01', slot: 'breakfast', stay: 's1', room: '205', dishes: [{ dishId: 'eggs', portions: 1 }] }, expect.any(String));
	await fireEvent.click(screen.getByRole('button', { name: 'No-show 205' }));
	await waitFor(() => expect(api.post).toHaveBeenLastCalledWith('/api/meals/no-show', { date: '2026-12-01', slot: 'breakfast', stay: 's1', room: '205' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Served 1 room, 1 portion' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Undo 102' }));
	await waitFor(() => expect(api.post).toHaveBeenLastCalledWith('/api/meals/undo', { date: '2026-12-01', slot: 'breakfast', stay: 's2', room: '102' }));
});

test('a refused tick shows who already did it', async () => {
	api.post.mockRejectedValue(new Error('Linh already marked this room.'));
	const onchange = vi.fn();
	render(ServeView, { meal, onchange });
	await fireEvent.click(screen.getByRole('button', { name: 'Served 2 205' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Serve anyway' }));
	expect(await screen.findByRole('alert')).toHaveTextContent('Linh already marked this room.');
	expect(onchange).toHaveBeenCalled();
});

test('served fields start blank and Save counted waits for every dish', async () => {
	const onclosed = vi.fn();
	render(CloseMealPanel, { meal, open: true, onclosed });
	const pho = screen.getByLabelText('Pho bo, 1 booked') as HTMLInputElement;
	expect(pho.value).toBe('');
	expect(screen.getByRole('button', { name: 'Save counted' })).toBeDisabled();
	await fireEvent.input(pho, { target: { value: '6' } });
	await fireEvent.input(screen.getByLabelText('Eggs and bread, 2 booked'), { target: { value: '3' } });
	await fireEvent.input(screen.getByLabelText('Walk-ins'), { target: { value: '1' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save counted' }));
	await waitFor(() => expect(onclosed).toHaveBeenCalled());
	expect(api.post).toHaveBeenCalledWith('/api/meals/close', {
		date: '2026-12-01', slot: 'breakfast', kind: 'counted', walkIns: 1, leftOver: null,
		dishes: [{ dishId: 'pho', served: 6 }, { dishId: 'eggs', served: 3 }]
	});
});

test('served fields are filled when every room is ticked, and as booked is an estimate', async () => {
	const ticked = { ...(meal as object), serving: [done, { ...waiting, status: 'no_show' }] } as never;
	render(CloseMealPanel, { meal: ticked, open: true, onclosed: vi.fn() });
	expect((screen.getByLabelText('Pho bo, 1 booked') as HTMLInputElement).value).toBe('1');
	expect((screen.getByLabelText('Eggs and bread, 2 booked') as HTMLInputElement).value).toBe('0');
	await fireEvent.click(screen.getByRole('button', { name: 'Close as booked (estimate)' }));
	expect(api.post).toHaveBeenCalledWith('/api/meals/close', { date: '2026-12-01', slot: 'breakfast', kind: 'as_booked', walkIns: 0, leftOver: null, dishes: [] });
});

test('history shows closed meals, and says which are estimates', async () => {
	api.get.mockResolvedValue({
		closes: [{ date: '2026-11-30', slot: 'breakfast', kind: 'as_booked', by: 'Linh', walkIns: 1, leftOver: 2, booked: 12, served: 11, noShows: ['102'], dishes: [{ name: 'Pho bo', served: 6 }] }]
	});
	render(History);
	expect(await screen.findByText('Breakfast, Nov 30')).toBeInTheDocument();
	expect(api.get).toHaveBeenCalledWith('/api/meals/history?from=2026-11-25&to=2026-12-01');
	expect(screen.getByText('As booked (estimate), by Linh')).toBeInTheDocument();
	expect(screen.getByText('Booked 12, served 11, walk-ins 1, left over 2')).toBeInTheDocument();
	expect(screen.getByText('Pho bo 6')).toBeInTheDocument();
	expect(screen.getByText('No-show: 102')).toBeInTheDocument();
});

test('history with nothing closed says so, and a failed load offers Retry', async () => {
	api.get.mockRejectedValueOnce(new Error('offline')).mockResolvedValue({ closes: [] });
	render(History);
	await fireEvent.click(await screen.findByRole('button', { name: 'Try again' }));
	expect(await screen.findByText('No meal was closed on these dates.')).toBeInTheDocument();
});

test('a meal on a later day cannot be served yet, and says why', () => {
	render(ServeView, { meal: { ...(meal as Record<string, unknown>), date: '2026-12-02' } as never, onchange: vi.fn() });
	expect((screen.getByRole('button', { name: 'Served 2 205' }) as HTMLButtonElement).disabled).toBe(true);
	expect(screen.getByText(/can be served on the day/)).toBeInTheDocument();
	for (const name of ['Part served 205', 'No-show 205']) expect((screen.getByRole('button', { name }) as HTMLButtonElement).disabled, name).toBe(true);
});
