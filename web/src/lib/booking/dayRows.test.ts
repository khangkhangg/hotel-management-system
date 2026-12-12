import { expect, test } from 'vitest';
import { dayRows, freeRooms, roomRanges } from './dayRows.ts';
import type { Room, Stay } from './types.ts';

const room = (number: string) => ({ id: 'r' + number, number, status: 'clean', roomTypeId: 't', roomTypeName: 'Deluxe' }) as Room;
const stay = (over: Partial<Stay>) =>
	({ id: 's', reservationId: 'x', status: 'confirmed', guestName: 'Ana', roomId: 'r101', from: '2026-11-24', to: '2026-11-26', ...over }) as Stay;
const rooms = [room('102'), room('101'), room('103')];
const day = '2026-11-25';

test('a stay is arriving, not checked in or leaving, and rows follow room order', () => {
	const stays = [
		stay({ id: 'a', roomId: 'r102', from: day, to: '2026-11-27' }),
		stay({ id: 'b', roomId: 'r101', from: '2026-11-23', to: day, status: 'checked_in' }),
		stay({ id: 'c', roomId: 'r103', from: '2026-11-24', to: '2026-11-27' })
	];
	expect(dayRows(rooms, stays, day, day).map((r) => [r.room, r.kind])).toEqual([
		['101', 'leaving'],
		['102', 'arriving'],
		['103', 'notArrived']
	]);
});

test('a guest who already arrived is in the house, and one who already left is gone', () => {
	const stays = [
		stay({ id: 'a', roomId: 'r101', from: day, to: '2026-11-27', status: 'checked_in' }),
		stay({ id: 'b', roomId: 'r102', from: day, to: '2026-11-27', status: 'checked_out' })
	];
	expect(dayRows(rooms, stays, day, day).map((r) => [r.room, r.kind])).toEqual([
		['101', 'inHouse'],
		['102', 'left']
	]);
});

test('stays on other days, cancelled stays and unassigned bookings leave no row', () => {
	const stays = [
		stay({ id: 'a', from: '2026-11-26', to: '2026-11-28' }),
		stay({ id: 'b', status: 'cancelled' }),
		stay({ id: 'c', status: 'no_show' }),
		stay({ id: 'd', roomId: null })
	];
	expect(dayRows(rooms, stays, day, day)).toEqual([]);
});

test('free rooms have no stay on that night; a room that is leaving is free', () => {
	const stays = [stay({ roomId: 'r101', to: day }), stay({ id: 'b', roomId: 'r102' })];
	expect(freeRooms(rooms, stays, day)).toEqual(['101', '103']);
});

test('a room that is out of order or blocked that night is not offered as free', () => {
	const blocked = [room('101'), room('102'), { ...room('103'), status: 'out_of_order' } as Room];
	const blocks = [{ id: 'b', roomId: 'r102', from: day, to: '2026-11-27', reason: 'leak' }];
	expect(freeRooms(blocked, [], day, blocks)).toEqual(['101']);
});

test('free room numbers fold into ranges so 50 rooms do not make a wall of numbers', () => {
	expect(roomRanges(['107', '108', '109', '110', '115', '202', '204'])).toBe('107-110, 115, 202, 204');
	expect(roomRanges(['101', '102'])).toBe('101, 102');
	expect(roomRanges([])).toBe('');
});

test('a booking not checked in does not count as staying up to today; a later day is a forecast', () => {
	const stays = [stay({ from: '2026-11-24', to: '2026-11-27' })];
	expect(dayRows(rooms, stays, day, day)[0].kind).toBe('notArrived');
	expect(dayRows(rooms, stays, day, '2026-11-24')[0].kind).toBe('inHouse');
});
