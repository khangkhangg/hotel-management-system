import { describe, expect, test } from 'vitest';
import { filterStays, freePerNight, changesRoomType } from './filter.ts';
import type { Room, Stay } from './types.ts';

const room = (id: string, type: string): Room => ({ id, number: id, floor: 1, status: 'clean', roomTypeId: type, roomTypeName: type });
const stay = (id: string, guest: string, over: Partial<Stay> = {}): Stay => ({
	id, reservationId: 'r' + id, code: 'C' + id, status: 'confirmed', guestName: guest, roomId: 'a', roomTypeId: 'std', roomTypeName: 'Standard',
	from: '2026-11-27', to: '2026-11-29', adults: 2, children: 0, total: 0, currency: 'VND', source: 'direct', ...over
});
const all = [stay('1', 'Cy Dao'), stay('2', 'Ana Reyes', { source: 'booking_com', status: 'checked_in', roomTypeId: 'dlx' }), stay('3', 'Eli Tran', { status: 'pending' })];

describe('filterStays', () => {
	test('no filter keeps every stay', () => expect(filterStays(all, {})).toHaveLength(3));
	test('searches the guest name and the code, ignoring case', () => {
		expect(filterStays(all, { search: 'reyes' }).map((s) => s.id)).toEqual(['2']);
		expect(filterStays(all, { search: 'c3' }).map((s) => s.id)).toEqual(['3']);
	});
	test('filters by room type, source and status together', () => {
		expect(filterStays(all, { roomTypeId: 'dlx' }).map((s) => s.id)).toEqual(['2']);
		expect(filterStays(all, { source: 'direct' }).map((s) => s.id)).toEqual(['1', '3']);
		expect(filterStays(all, { source: 'direct', status: 'pending' }).map((s) => s.id)).toEqual(['3']);
	});
});

describe('freePerNight', () => {
	test('sellable rooms minus booked rooms, per night', () => {
		const rooms = [room('a', 'std'), room('b', 'std'), room('c', 'std')];
		const stays = [stay('1', 'A', { from: '2026-11-27', to: '2026-11-28' }), stay('2', 'B', { from: '2026-11-27', to: '2026-11-29' })];
		expect(freePerNight(stays, rooms, ['2026-11-27', '2026-11-28', '2026-11-29'])).toEqual([1, 2, 3]);
	});
	test('a room that is out of order is not sellable', () => {
		const rooms = [room('a', 'std'), { ...room('b', 'std'), status: 'out_of_order' }];
		expect(freePerNight([], rooms, ['2026-11-27'])).toEqual([1]);
	});
});

describe('freePerNight with an oversold room type', () => {
	test('a type with more stays than rooms does not hide the free rooms of another type', () => {
		const rooms = [room('a', 'std'), room('b', 'dlx'), room('c', 'dlx')];
		const stays = [stay('1', 'A', { roomId: null, roomTypeId: 'std' }), stay('2', 'B', { roomId: null, roomTypeId: 'std' })];
		expect(freePerNight(stays, rooms, ['2026-11-27'])).toEqual([2]);
	});
});

describe('freePerNight with blocks', () => {
	test('a blocked room is not free on its blocked nights only', () => {
		const rooms = [room('a', 'std'), room('b', 'std')];
		const blocks = [{ id: 't', roomId: 'a', from: '2026-11-28', to: '2026-11-29', reason: 'Leak' }];
		expect(freePerNight([], rooms, ['2026-11-27', '2026-11-28', '2026-11-29'], blocks)).toEqual([2, 1, 2]);
	});
});

describe('changesRoomType', () => {
	const rooms = [room('a', 'std'), room('b', 'std'), room('c', 'dlx')];
	test('moving to a room of another type changes the rate, so it needs a confirm', () => {
		expect(changesRoomType(rooms, stay('1', 'Cy'), 'c')).toBe(true);
	});
	test('same type, or no room yet, needs none', () => {
		expect(changesRoomType(rooms, stay('1', 'Cy'), 'b')).toBe(false);
		expect(changesRoomType(rooms, stay('1', 'Cy'), 'zzz')).toBe(false);
	});
});
