import { expect, test } from 'vitest';
import { averageOccupancy, nightlyOccupancy, occupancyFor } from './occupancy.ts';
import type { Room, Stay } from './types.ts';

const stay = (from: string, to: string, status: Stay['status'] = 'confirmed') => ({ id: from + to + status, from, to, status }) as Stay;

test('a night counts every stay that sleeps in it, and not the day it leaves', () => {
	const rows = nightlyOccupancy([stay('2026-11-24', '2026-11-26'), stay('2026-11-25', '2026-11-26')], 4, ['2026-11-24', '2026-11-25', '2026-11-26']);
	expect(rows.map((r) => r.booked)).toEqual([1, 2, 0]);
	expect(rows[1]).toEqual({ date: '2026-11-25', booked: 2, total: 4, percent: 50 });
});

test('an overbooked night reads 100 percent, never more, and the average does not count the extra', () => {
	const rows = nightlyOccupancy([stay('2026-11-24', '2026-11-25'), stay('2026-11-24', '2026-11-25'), stay('2026-11-24', '2026-11-25')], 2, ['2026-11-24']);
	expect(rows[0]).toEqual({ date: '2026-11-24', booked: 3, total: 2, percent: 100 });
	expect(averageOccupancy(rows)).toBe(100);
});

test('cancelled and no-show stays hold no room', () => {
	const rows = nightlyOccupancy([stay('2026-11-24', '2026-11-25', 'cancelled'), stay('2026-11-24', '2026-11-25', 'no_show'), stay('2026-11-24', '2026-11-25', 'pending')], 2, ['2026-11-24']);
	expect(rows[0].booked).toBe(1);
});

test('the average is room nights booked over room nights on sale, and is zero for a hotel with no rooms', () => {
	const rows = nightlyOccupancy([stay('2026-11-24', '2026-11-25')], 4, ['2026-11-24', '2026-11-25']);
	expect(averageOccupancy(rows)).toBe(13); // 1 of 8, rounded
	expect(averageOccupancy(nightlyOccupancy([], 0, ['2026-11-24']))).toBe(0);
});

test('occupancy for one room type counts only its stays and its rooms', () => {
	const rooms = [{ id: 'r1', roomTypeId: 'deluxe' }, { id: 'r2', roomTypeId: 'deluxe' }, { id: 'r3', roomTypeId: 'suite' }] as Room[];
	const stays = [{ ...stay('2026-11-24', '2026-11-25'), roomTypeId: 'deluxe' }, { ...stay('2026-11-24', '2026-11-25'), roomTypeId: 'suite' }] as Stay[];
	expect(occupancyFor(stays, rooms, 'deluxe', ['2026-11-24'])).toEqual([{ date: '2026-11-24', booked: 1, total: 2, percent: 50 }]);
	expect(occupancyFor(stays, rooms, 'suite', ['2026-11-24'])[0].percent).toBe(100);
});

