import { expect, test } from 'vitest';
import { ApiError } from '../api.ts';
import { applyHolds, applyPending, enqueue, inspectedRooms, flush, loadQueue, saveQueue, type Change } from './queue.ts';

const task = (id: string, status: string, room = '101'): Change => ({
	id: `${id}-${status}`,
	kind: 'task',
	path: `/api/housekeeping/tasks/${id}`,
	method: 'PATCH',
	body: { status },
	room,
	label: status
});

test('taps wait in the order they were made and survive a reload', () => {
	const store = new Map<string, string>();
	const storage = { getItem: (k: string) => store.get(k) ?? null, setItem: (k: string, v: string) => void store.set(k, v) };
	let q = enqueue([], task('a', 'in_progress'));
	q = enqueue(q, task('a', 'done'));
	saveQueue(q, 'u1', storage);
	expect(loadQueue('u1', storage).map((c) => c.id)).toEqual(['a-in_progress', 'a-done']);
	expect(loadQueue('u1', { getItem: () => '{not json', setItem: () => {} })).toEqual([]);
});

test('waiting taps belong to the person who made them: another sign-in never sees or sends them', () => {
	const m = new Map<string, string>();
	const storage = { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v) };
	saveQueue([task('a', 'done')], 'tuan', storage);
	expect(loadQueue('lan', storage)).toEqual([]);
	saveQueue([task('b', 'done')], 'lan', storage);
	expect(loadQueue('tuan', storage).map((c) => c.id)).toEqual(['a-done']);
	expect(loadQueue('', storage)).toEqual([]); // nobody signed in: nothing to send
});

test('sending goes in order; a refused change is reported and the rest still go', async () => {
	const sent: string[] = [];
	const send = async (c: Change) => {
		if (c.id === 'b-done') throw new ApiError(404, 'not_found', 'gone');
		sent.push(c.id);
	};
	const r = await flush([task('a', 'in_progress'), task('b', 'done'), task('c', 'done')], send);
	expect(sent).toEqual(['a-in_progress', 'c-done']);
	expect(r.sent).toBe(2);
	expect(r.failed.map((c) => c.id)).toEqual(['b-done']);
	expect(r.left).toEqual([]);
});

test('a lost connection stops the sending and keeps what is left, in order', async () => {
	const send = async (c: Change) => {
		if (c.id === 'b-done') throw new TypeError('Failed to fetch');
	};
	const r = await flush([task('a', 'in_progress'), task('b', 'done'), task('c', 'done')], send);
	expect(r.sent).toBe(1);
	expect(r.left.map((c) => c.id)).toEqual(['b-done', 'c-done']);
	expect(r.failed).toEqual([]);
});

test('a server error is retried later, not dropped', async () => {
	const r = await flush([task('a', 'done')], async () => {
		throw new ApiError(500, 'error', 'boom');
	});
	expect(r.left).toHaveLength(1);
	expect(r.failed).toEqual([]);
});

test('waiting taps show on the list as if they were done', () => {
	const tasks = [
		{ id: 'a', status: 'todo' },
		{ id: 'b', status: 'todo' }
	];
	const out = applyPending(tasks, [task('a', 'in_progress'), task('a', 'done')]);
	expect(out.map((t) => t.status)).toEqual(['done', 'todo']);
	expect(tasks[0].status).toBe('todo');
});

test('a waiting hold change shows at once: set, replaced, or taken away', () => {
	const hold = (room: string, hold: string): Change => ({ id: room + hold, kind: 'hold', method: 'PUT', path: `/api/housekeeping/holds/${room}`, body: { date: '2026-11-23', hold }, room, label: hold });
	const now = [{ roomId: 'r1', hold: 'dnd', reason: '' }, { roomId: 'r2', hold: 'refused', reason: '' }];
	const out = applyHolds(now, [hold('r1', ''), hold('r3', 'dnd'), hold('r2', 'dnd')]);
	expect(out.map((h) => `${h.roomId}:${h.hold}`).sort()).toEqual(['r2:dnd', 'r3:dnd']);
});

test('an inspection made with no signal waits in the queue and marks its room as checked', async () => {
	const inspection = (room: string): Change => ({ id: `i-${room}`, kind: 'inspection', method: 'POST', path: `/api/rooms/${room}/inspection`, body: { failed: [], fixed: [], note: '' }, room: '205', label: 'Passed' });
	const q = enqueue(enqueue([], task('a', 'done')), inspection('r1'));
	expect([...inspectedRooms(q)]).toEqual(['r1']);
	const sent: string[] = [];
	const r = await flush(q, async (c: Change) => void sent.push(c.id));
	expect(sent).toEqual(['a-done', 'i-r1']);
	expect(r.left).toEqual([]);
});
