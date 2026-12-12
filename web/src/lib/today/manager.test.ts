import { expect, test } from 'vitest';
import { buildToday } from './today.ts';
import { leastBusy, movements, openIssues, planAfter, sendOption, shiftLoad, suggestedAssignments, suggestionsByPerson, stuckToday, freeCleanRooms, type Task } from './manager.ts';
import type { Room, Stay } from '#lib/booking/types.ts';

const today = '2026-11-25';
const now = new Date('2026-11-25T12:00:00Z');
const room = (number: string, status: string): Room => ({ id: 'room' + number, number, status, floor: 1, roomTypeId: 't1', roomTypeName: 'Deluxe' }) as Room;
const stay = (guestName: string, over: Partial<Stay> = {}): Stay =>
	({ id: 's-' + guestName, reservationId: 'r-' + guestName, code: 'C', status: 'confirmed', guestName, roomId: null, roomTypeId: 't1', roomTypeName: 'Deluxe', from: today, to: '2026-11-27', adults: 2, children: 0, total: 24000, currency: 'USD', source: 'direct', balance: 0, ...over }) as Stay;
const task = (roomNumber: string, over: Partial<Task> = {}): Task => ({ id: 't' + roomNumber, roomId: 'room' + roomNumber, roomNumber, status: 'open', assignedTo: null, ...over });
const rooms = [room('101', 'dirty'), room('102', 'clean')];

test('stuck today lists arrivals with no room or a room that is not ready, and says which', () => {
	const stays = [stay('Ana'), stay('Eli', { roomId: 'room101' }), stay('Dara', { roomId: 'room102' })];
	const rows = stuckToday(buildToday({ rooms, stays }, [], today, now));
	expect(rows.map((r) => [r.guest, r.kind, r.roomId])).toEqual([['Ana', 'no_room', null], ['Eli', 'not_ready', 'room101']]);
});

test('a guest who only owes money is not stuck', () => {
	const stays = [stay('Dara', { roomId: 'room102', balance: 500 })];
	expect(stuckToday(buildToday({ rooms, stays }, [], today, now))).toEqual([]);
});

test('arrivals and leaving show names, arrivals first', () => {
	const stays = [stay('Zed', { status: 'checked_in', from: '2026-11-23', to: today }), stay('Ana'), stay('Hana', { status: 'checked_in', from: '2026-11-24', to: '2026-11-28' })];
	expect(movements({ rooms, stays }, today).map((m) => [m.guest, m.direction])).toEqual([['Ana', 'arriving'], ['Zed', 'leaving']]);
});

test('shift load counts open rooms per housekeeper and lists rooms nobody holds', () => {
	const people = [{ id: 'u1', name: 'Tuan', role: 'housekeeping' }, { id: 'u2', name: 'Mai', role: 'housekeeping' }, { id: 'u3', name: 'Lan', role: 'front_desk' }];
	const tasks = [task('101', { assignedTo: 'u1' }), task('103', { assignedTo: 'u1' }), task('102'), task('104', { assignedTo: 'u1', status: 'done' })];
	const load = shiftLoad(tasks, people, new Set(['u1', 'u2', 'u3']));
	expect(load.crew).toEqual([{ id: 'u1', name: 'Tuan', rooms: ['101', '103'] }, { id: 'u2', name: 'Mai', rooms: [] }]);
	expect(load.unheld).toEqual(['102']);
});

test('the least busy housekeeper gets the room, ties go to the first name', () => {
	const crew = [{ id: 'u1', name: 'Tuan', rooms: ['1', '2'] }, { id: 'u2', name: 'Mai', rooms: ['3'] }, { id: 'u3', name: 'Bao', rooms: ['4'] }];
	expect(leastBusy(crew)?.name).toBe('Mai');
	expect(leastBusy([])).toBeUndefined();
});

test('Send to offers the least busy housekeeper only for a room with an open task nobody holds', () => {
	const crew = [{ id: 'u1', name: 'Tuan', rooms: ['1'] }, { id: 'u2', name: 'Mai', rooms: [] }];
	expect(sendOption('room101', [task('101')], crew)).toMatchObject({ kind: 'send', task: { id: 't101' }, to: { name: 'Mai' } });
	expect(sendOption('room101', [task('101', { assignedTo: 'u1' })], crew)).toEqual({ kind: 'held', by: 'Tuan' });
	expect(sendOption('room101', [task('101', { status: 'done' })], crew)).toEqual({ kind: 'none' });
	expect(sendOption('room101', [task('101')], [])).toEqual({ kind: 'nobody' });
	expect(sendOption('room101', [task('101', { assignedTo: 'u9' })], crew, 0, [{ id: 'u9', name: 'Bao', rooms: ['101'] }])).toEqual({ kind: 'held', by: 'Bao' });
});

test('an arrival with no room gets the next dirty room nobody holds, one room per row', () => {
	const crew = [{ id: 'u1', name: 'Tuan', rooms: [] }];
	const tasks = [task('105', { roomStatus: 'dirty' }), task('102', { roomStatus: 'dirty' }), task('103', { assignedTo: 'u1' })];
	expect(sendOption(null, tasks, crew, 0)).toMatchObject({ kind: 'send', task: { roomNumber: '102' } });
	expect(sendOption(null, tasks, crew, 1)).toMatchObject({ kind: 'send', task: { roomNumber: '105' } });
	expect(sendOption(null, tasks, crew, 2)).toEqual({ kind: 'none' });
});

test('open issues leave out finished ones, oldest first, with their age in minutes', () => {
	const tickets = [
		{ id: 'a', roomNumber: '104', description: 'Leak', status: 'open', createdAt: '2026-11-22T12:00:00Z' },
		{ id: 'b', roomNumber: '201', description: 'Air con', status: 'in_progress', createdAt: '2026-11-24T12:00:00Z' },
		{ id: 'c', roomNumber: '105', description: 'Lamp', status: 'done', createdAt: '2026-11-20T12:00:00Z' }
	];
	expect(openIssues(tickets, now).map((i) => [i.roomNumber, i.minutes])).toEqual([['104', 3 * 1440], ['201', 1440]]);
});

test('Suggested for you gives each room nobody holds to whoever has the fewest rooms so far', () => {
	const people = [{ id: 'u1', name: 'Tuan', role: 'housekeeping' }, { id: 'u2', name: 'Mai', role: 'housekeeping' }];
	const tasks = [task('101', { assignedTo: 'u1' }), task('102'), task('103')];
	expect(suggestedAssignments(tasks, people, new Set(['u1', 'u2'])).map((s) => [s.task.roomNumber, s.to.name])).toEqual([['102', 'Mai'], ['103', 'Tuan']]);
	expect(suggestedAssignments(tasks, [], new Set())).toEqual([]);
});

test('the plan shows each housekeeper with the rooms they hold and the rooms the suggestions would add', () => {
	const people = [{ id: 'u1', name: 'Tuan', role: 'housekeeping' }, { id: 'u2', name: 'Mai', role: 'housekeeping' }];
	const tasks = [task('101', { assignedTo: 'u1' }), task('102'), task('103')];
	const on = new Set(['u1', 'u2']);
	expect(planAfter(shiftLoad(tasks, people, on).crew, suggestedAssignments(tasks, people, on))).toEqual([
		{ id: 'u1', name: 'Tuan', rooms: ['101'], adds: ['103'] },
		{ id: 'u2', name: 'Mai', rooms: [], adds: ['102'] }
	]);
});

test('rooms offered to the same person become one row', () => {
	const people = [{ id: 'u1', name: 'Tuan', role: 'housekeeping' }];
	const rows = suggestionsByPerson(suggestedAssignments([task('101'), task('102'), task('103')], people, new Set(['u1'])));
	expect(rows.map((r) => [r.to.name, r.tasks.map((x) => x.roomNumber)])).toEqual([['Tuan', ['101', '102', '103']]]);
});

test('a room that cannot take the arrival is answered with the clean, free rooms of its type that can', () => {
	const room = (number: string, status: string, typeId = 't1') => ({ id: 'room' + number, number, floor: 1, status, roomTypeId: typeId, roomTypeName: 'Deluxe' }) as Room;
	const rooms = [room('105', 'dirty'), room('108', 'clean'), room('109', 'clean'), room('110', 'clean', 't2'), room('111', 'dirty')];
	const stays = [stay('Ana', { roomId: 'room108', from: today, to: '2026-11-27' })];
	expect(freeCleanRooms({ rooms, stays }, today, 't1')).toEqual(['109']);
	stays.push(stay('Bo', { roomId: 'room109', status: 'checked_in', from: '2026-11-24', to: '2026-11-26' }));
	expect(freeCleanRooms({ rooms, stays }, today, 't1')).toEqual([]);
});

test('a guest with no room is never pointed at a room that is already clean', () => {
	const task = (roomNumber: string, roomStatus: string) => ({ id: roomNumber, roomId: roomNumber, roomNumber, status: 'pending', roomStatus, assignedTo: null });
	const crew = [{ id: 'h1', name: 'Hoa', rooms: [] }];
	const o = sendOption(null, [task('106', 'clean'), task('110', 'dirty')], crew);
	expect(o.kind === 'send' && o.task.roomNumber).toBe('110');
	expect(sendOption(null, [task('106', 'clean')], crew).kind).toBe('none');
});

test('only clocked-in housekeepers are the crew, and an absent one who holds rooms is listed apart', () => {
	const people = [{ id: 'u1', name: 'Tuan', role: 'housekeeping' }, { id: 'u2', name: 'Hoa', role: 'housekeeping' }, { id: 'u3', name: 'Bao', role: 'housekeeping' }];
	const tasks = [task('101', { assignedTo: 'u3' }), task('102')];
	const load = shiftLoad(tasks, people, new Set(['u1']));
	expect(load.crew).toEqual([{ id: 'u1', name: 'Tuan', rooms: [] }]);
	expect(load.away).toEqual([{ id: 'u3', name: 'Bao', rooms: ['101'] }]);
	expect(suggestedAssignments(tasks, people, new Set(['u1'])).map((s) => s.to.name)).toEqual(['Tuan']);
});
