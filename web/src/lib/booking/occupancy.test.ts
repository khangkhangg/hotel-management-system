import { expect, test } from 'vitest';
import { averageOccupancy, nightlyOccupancy } from './occupancy.ts';
import type { Stay } from './types.ts';

const stay = (from: string, to: string, status: Stay['status'] = 'confirmed') => ({ id: from + to + status, from, to, status }) as Stay;

test('a night counts every stay that sleeps in it, and not the day it leaves', () => {
	const rows = nightlyOccupancy([stay('2026-11-24', '2026-11-26'), stay('2026-11-25', '2026-11-26')], 4, ['2026-11-24', '2026-11-25', '2026-11-26']);
	expect(rows.map((r) => r.booked)).toEqual([1, 2, 0]);
	expect(rows[1]).toEqual({ date: '2026-11-25', booked: 2, total: 4, percent: 50 });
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
