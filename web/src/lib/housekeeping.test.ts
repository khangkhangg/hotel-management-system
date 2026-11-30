import { expect, test } from 'vitest';
import { cleaningOrder } from './housekeeping.ts';

const task = (n: string, arrivalToday: boolean, status = 'todo') => ({ roomNumber: n, arrivalToday, status });

test('rooms with a guest arriving today come first, finished ones last', () => {
	const list = [task('102', false), task('101', true), task('103', false, 'done'), task('104', true)];
	expect(cleaningOrder(list).map((t) => t.roomNumber)).toEqual(['101', '104', '102', '103']);
});

test('the order inside a group follows the room number', () => {
	expect(cleaningOrder([task('20', false), task('3', false)]).map((t) => t.roomNumber)).toEqual(['3', '20']);
});

import { forPerson, yoursAndRest } from './housekeeping.ts';

const job = (roomNumber: string, assignedTo: string | null, over: Partial<{ arrivalToday: boolean; status: string }> = {}) => ({ roomNumber, assignedTo, arrivalToday: false, status: 'todo', ...over });

test('a housekeeper sees their own rooms first, then rooms nobody has, and not what is another person\'s', () => {
	const list = [job('105', 'other'), job('101', null), job('103', 'me'), job('102', 'me', { arrivalToday: true }), job('104', null, { arrivalToday: true })];
	expect(forPerson(list, 'me', 'housekeeping').map((x) => x.roomNumber)).toEqual(['102', '103', '104', '101']);
});

test('a manager or owner sees every room, in the usual cleaning order', () => {
	const list = [job('105', 'other'), job('101', null), job('103', 'me', { arrivalToday: true })];
	expect(forPerson(list, 'me', 'manager').map((x) => x.roomNumber)).toEqual(['103', '101', '105']);
	expect(forPerson(list, 'me', 'owner')).toHaveLength(3);
});

test('a housekeeper gets their own rooms apart from the rest, and a manager gets one group', () => {
	const list = [job('105', 'other'), job('101', null), job('103', 'me'), job('102', 'me', { arrivalToday: true })];
	const hk = yoursAndRest(list, 'me', 'housekeeping');
	expect(hk.yours.map((x) => x.roomNumber)).toEqual(['102', '103']);
	expect(hk.rest.map((x) => x.roomNumber)).toEqual(['101']);
	const m = yoursAndRest(list, 'me', 'manager');
	expect(m.yours).toEqual([]);
	expect(m.rest).toHaveLength(4);
});
