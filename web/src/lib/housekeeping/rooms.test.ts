import { expect, test } from 'vitest';
import { allDone, hotelClock, splitRooms } from './rooms.ts';

const room = (number: string, status: string) => ({ id: 'id' + number, number, floor: 1, status, roomTypeId: 't', roomTypeName: 'Deluxe' });
const task = (roomId: string, status = 'todo') => ({ id: 'task' + roomId, roomId, status });

test('rooms that need cleaning and are not on the task list go to To clean, the rest to Other rooms, and a room on the task list is in neither', () => {
	const rooms = [room('101', 'dirty'), room('102', 'dirty'), room('103', 'clean'), room('104', 'inspect'), room('105', 'out_of_order')];
	const r = splitRooms(rooms, [task('id102')]);
	expect(r.toClean.map((x) => x.number)).toEqual(['101', '104']);
	// 102 is on today's list, so it appears there and nowhere else on the screen.
	expect(r.others.map((x) => x.number)).toEqual(['103', '105']);
});

test('a finished task no longer hides its room from To clean', () => {
	const r = splitRooms([room('101', 'dirty')], [task('id101', 'done')]);
	expect(r.toClean.map((x) => x.number)).toEqual(['101']);
	expect(r.others).toEqual([]);
});

test('a clean room whose task is done is listed once when the list is read only', () => {
	const rooms = [room('301', 'clean'), room('302', 'clean')];
	const r = splitRooms(rooms, [task('id301', 'done')], true);
	expect(r.others.map((x) => x.number)).toEqual(['302']);
	expect(splitRooms(rooms, [task('id301', 'done')]).others.map((x) => x.number)).toEqual(['301', '302']);
});

test('with no tasks every room is in exactly one list, ordered by floor then number', () => {
	const rooms = [room('201', 'clean'), room('102', 'clean'), room('101', 'dirty')];
	rooms[0].floor = 2;
	const r = splitRooms(rooms, []);
	expect([...r.toClean, ...r.others].map((x) => x.number)).toEqual(['101', '102', '201']);
});

test('a housekeeper is all done only when they have rooms and every one is done; the clock shows the hotel time', () => {
	expect(allDone([])).toBe(false);
	expect(allDone([{ status: 'done' }, { status: 'in_progress' }])).toBe(false);
	expect(allDone([{ status: 'done' }, { status: 'done' }])).toBe(true);
	expect(hotelClock('2026-11-27T04:19:00Z', 'Asia/Ho_Chi_Minh')).toBe('11:19 AM');
});
