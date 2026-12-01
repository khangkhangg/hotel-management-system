import { beforeEach, expect, test, vi } from 'vitest';
import { loadQueue, saveQueue } from '#lib/housekeeping/queue.ts';
import { session } from '#lib/session.svelte.ts';
import { connection } from '#lib/shell/connection.svelte.ts';
import { keepMeal, keptMeal, tickChange, withQueued } from './offline.ts';
import type { KitchenMeal } from './kitchen.ts';

const send = vi.hoisted(() => vi.fn());
vi.mock('../housekeeping/queue.ts', async (real) => ({ ...(await real<typeof import('../housekeeping/queue.ts')>()), sendChange: send }));

const meal = (date: string, slot: string) =>
	({
		date,
		slot,
		allergies: [{ room: '205', allergens: ['gluten'] }],
		serving: [{ stay: 's1', room: '205', status: 'waiting', dishes: [{ id: 'eggs', portions: 2, served: 0 }, { id: 'pho', portions: 1, served: 0 }] }]
	}) as unknown as KitchenMeal;
const body = { date: '2026-12-01', slot: 'breakfast', stay: 's1', room: '205' };

beforeEach(() => {
	localStorage.clear();
	send.mockReset().mockResolvedValue(undefined);
});

test('queued ticks are sent once', async () => {
	const first = tickChange(body, 'Served 3');
	const later = tickChange({ ...body, stay: 's2', room: '102' }, 'Served 1');
	saveQueue([first], 'u1');
	// the second tick is made while the first is still on its way
	send.mockImplementationOnce(async () => saveQueue([...loadQueue('u1'), later], 'u1'));
	const stop = connection.start('u1');
	await Promise.all([connection.send(), connection.send()]);
	expect(send.mock.calls.map(([c]) => c.id)).toEqual([first.id]);
	expect(first).toMatchObject({ kind: 'meal', method: 'POST', path: '/api/meals/serve', body, room: '205' });
	expect(loadQueue('u1').map((c) => c.id)).toEqual([later.id]);
	await connection.send();
	await connection.send();
	expect(send.mock.calls.map(([c]) => c.id)).toEqual([first.id, later.id]);
	stop();
});

test('a change kept while offline joins the same list', () => {
	const stop = connection.start('u1');
	connection.keep(tickChange(body, 'Served 3'));
	expect(connection.kept).toHaveLength(1);
	expect(loadQueue('u1')).toHaveLength(1);
	stop();
});

test('sign-out clears cached allergy data', () => {
	keepMeal('u1', 'p1', meal('2026-12-01', 'breakfast'));
	expect(JSON.stringify(localStorage)).toContain('gluten');
	session.clear();
	expect(keptMeal('u1', 'p1', '', '')).toBeNull();
	expect(JSON.stringify(localStorage)).not.toContain('gluten');
});

test('kept meals belong to 1 person and hotel, and only the last 9 stay', () => {
	for (let day = 10; day < 20; day++) keepMeal('u1', 'p1', meal(`2026-12-${day}`, 'breakfast'));
	expect(keptMeal('u1', 'p1', '', '')?.date).toBe('2026-12-19');
	expect(keptMeal('u1', 'p1', '2026-12-11', 'breakfast')?.date).toBe('2026-12-11');
	expect(keptMeal('u1', 'p1', '2026-12-10', 'breakfast')).toBeNull();
	expect(keptMeal('u1', 'p2', '', '')).toBeNull();
	expect(keptMeal('u2', 'p1', '', '')).toBeNull();
	keepMeal('u2', 'p1', meal('2026-12-01', 'lunch'));
	expect(keptMeal('u1', 'p1', '', '')).toBeNull();
});

test('a queued tick shows its room as served, for that meal only', () => {
	const whole = withQueued(meal('2026-12-01', 'breakfast'), [tickChange(body, '')]);
	expect(whole.serving[0]).toMatchObject({ status: 'served', queued: true, dishes: [{ served: 2 }, { served: 1 }] });
	const part = withQueued(meal('2026-12-01', 'breakfast'), [tickChange({ ...body, dishes: [{ dishId: 'eggs', portions: 1 }] }, '')]);
	expect(part.serving[0].dishes.map((d) => d.served)).toEqual([1, 0]);
	expect(withQueued(meal('2026-12-01', 'lunch'), [tickChange(body, '')]).serving[0].status).toBe('waiting');
});
