import { describe, expect, test } from 'vitest';
import { cellKey, leftEffect, hotelTotals, changes, effect, effectLine, groupRuns, plainMoney, rectangle, signedMoney, suggestionEffect, type Row, type Suggestion } from './grid.ts';

const day = (date: string, price: number | null, sold = 0) => ({ date, price, sold, total: 4, closed: false, minStay: 1 });
const rows: Row[] = [
	{ ratePlanId: 'p1', ratePlanName: 'Flexible', roomTypeId: 't1', roomType: 'Deluxe', floor: 9000, ceiling: 18000, lowest: null, days: [day('2026-12-01', 12000, 2), day('2026-12-02', 12000, 4), day('2026-12-03', 13000, 0)] },
	{ ratePlanId: 'p2', ratePlanName: 'Flexible', roomTypeId: 't2', roomType: 'Suite', floor: null, ceiling: null, lowest: null, days: [day('2026-12-01', null), day('2026-12-02', 20000, 1), day('2026-12-03', 20000, 1)] }
];

describe('rectangle', () => {
	test('covers the block between two cells, whichever way it was dragged', () => {
		const keys = rectangle(rows, { row: 1, col: 2 }, { row: 0, col: 1 });
		expect([...keys].sort()).toEqual(['p1|2026-12-02', 'p1|2026-12-03', 'p2|2026-12-02', 'p2|2026-12-03']);
	});
});

describe('effect', () => {
	test('counts nights, names the room type and sums revenue at the rooms already sold', () => {
		const e = effect(rows, new Set([cellKey('p1', '2026-12-01'), cellKey('p1', '2026-12-02')]), 14000);
		expect(e).toMatchObject({ nights: 2, types: ['Deluxe'], oldLow: 12000, oldHigh: 12000, delta: 2000 * 2 + 2000 * 4, outside: null });
	});
	test('a night with no price yet adds no revenue because nothing is known to compare', () => {
		const e = effect(rows, new Set([cellKey('p2', '2026-12-01')]), 15000);
		expect(e).toMatchObject({ nights: 1, oldLow: null, delta: 0 });
	});
	test('lists each room type once and reports a price beyond the limits', () => {
		const e = effect(rows, new Set([cellKey('p1', '2026-12-03'), cellKey('p2', '2026-12-03')]), 19000);
		expect(e.types).toEqual(['Deluxe', 'Suite']);
		expect(e.outside).toEqual({ type: 'Deluxe', kind: 'max', limit: 18000 });
		expect(effect(rows, new Set([cellKey('p1', '2026-12-03')]), 8000).outside).toEqual({ type: 'Deluxe', kind: 'min', limit: 9000 });
	});
	test('no price typed means no change to count', () => {
		expect(effect(rows, new Set([cellKey('p1', '2026-12-01')]), null).delta).toBe(0);
	});
});

test('changes lists one price change per selected night', () => {
	expect(changes(new Set(['p1|2026-12-01', 'p2|2026-12-03']), 15000)).toEqual([
		{ ratePlanId: 'p1', date: '2026-12-01', price: 15000 },
		{ ratePlanId: 'p2', date: '2026-12-03', price: 15000 }
	]);
});

describe('the effect line', () => {
	const tr = (k: string, p: Record<string, string | number> = {}) => [k, ...Object.values(p)].join('|');
	const line = (keys: string[], price: number | null) => effectLine(effect(rows, new Set(keys), price), price, 'USD', tr);
	test('says nights, room type, old and new price and the revenue, in that order', () => {
		expect(line(['p1|2026-12-01', 'p1|2026-12-02'], 14000)).toBe('priceGrid.effect.same|priceGrid.nights.many|2|Deluxe|$120|$140|+$120');
	});
	test('says so when the old prices differ, when there was none, and when no price is typed', () => {
		expect(line(['p1|2026-12-01', 'p1|2026-12-03'], 14000)).toContain('priceGrid.effect.varied');
		expect(line(['p2|2026-12-01'], 14000)).toContain('priceGrid.effect.fresh');
		expect(line(['p1|2026-12-01'], null)).toContain('priceGrid.effect.pick');
		expect(line(['p1|2026-12-01', 'p2|2026-12-02'], 14000)).toContain('priceGrid.effect.types|2');
		expect(line(['p1|2026-12-03'], 13000)).toContain('priceGrid.effect.zero');
	});
	test('money without empty cents, and with a sign for a change', () => {
		expect(plainMoney(12000, 'USD')).toBe('$120');
		expect(plainMoney(12050, 'USD')).toBe('$120.50');
		expect(signedMoney(24000, 'USD')).toBe('+$240');
		expect(signedMoney(-24000, 'USD')).toBe('-$240');
	});
});

const sg = (date: string, price: number, over: Partial<Suggestion> = {}): Suggestion => ({
	date, ratePlanId: 'p1', ratePlanName: 'Flexible', roomType: 'Deluxe', current: 10000, price, occupancy: 0.9, competitor: null, reasons: ['Busy'], held: '', sold: 3, floor: null, ceiling: null, ...over
});

describe('suggestions', () => {
	test('nights next to each other with the same change and reason become one line', () => {
		const g = groupRuns([sg('2026-12-02', 11000), sg('2026-12-01', 11000), sg('2026-12-05', 11000)]);
		expect(g.map((x) => [x.from, x.to, x.nights.length])).toEqual([['2026-12-01', '2026-12-02', 2], ['2026-12-05', '2026-12-05', 1]]);
	});
	test('the effect adds the change times the rooms sold for each checked night', () => {
		expect(suggestionEffect([sg('2026-12-01', 11000), sg('2026-12-02', 9000, { sold: 1 })])).toBe(1000 * 3 - 1000 * 1);
	});
});

describe('the night panel', () => {
	test('the effect is the price change times the rooms still unsold', () => {
		expect(leftEffect({ price: 185000, sold: 7, total: 10 }, 205000)).toEqual({ left: 3, delta: 60000 });
		expect(leftEffect({ price: null, sold: 0, total: 10 }, 205000)).toEqual({ left: 10, delta: 0 });
	});
	test('a room type with two rate plans counts its rooms once', () => {
		const twoPlans: Row[] = [rows[0], { ...rows[0], ratePlanId: 'other-plan' }];
		expect(hotelTotals(twoPlans, '2026-12-02')).toEqual(hotelTotals([rows[0]], '2026-12-02'));
	});
	test('the whole hotel is the sum over the room types on that night', () => {
		const two: Row[] = [rows[0], rows[1]];
		expect(hotelTotals(two, '2026-12-02')).toEqual({ sold: 5, total: 8, percent: 63 });
	});
});
