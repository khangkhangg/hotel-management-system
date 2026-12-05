import { expect, test } from 'vitest';
import { foldQuietNights } from './nights.ts';

const n = (date: string, booked = 0, pickup = 0, pickupBefore = 0) => ({ date, booked, pickup, pickupBefore });

test('a run of nights with nothing booked and nothing picked up becomes one row, nights with numbers stay apart', () => {
	const rows = foldQuietNights([n('2026-12-05', 14, 14), n('2026-12-06', 9, 9), n('2026-12-07'), n('2026-12-08'), n('2026-12-09'), n('2026-12-10', 1, 0, 1), n('2026-12-11')]);
	expect(rows.map((r) => [r.date, r.to ?? null])).toEqual([['2026-12-05', null], ['2026-12-06', null], ['2026-12-07', '2026-12-09'], ['2026-12-10', null], ['2026-12-11', null]]);
});

test('two quiet nights in a row are folded, one alone is not', () => {
	expect(foldQuietNights([n('2026-12-07'), n('2026-12-08')]).length).toBe(1);
	expect(foldQuietNights([n('2026-12-07')])[0].to).toBeUndefined();
});
