import { describe, expect, it } from 'vitest';
import { barShare, changeOf, periodRange, sameDaysLastYear } from './profit.ts';

describe('periodRange', () => {
	it('runs from the start of the period to today', () => {
		expect(periodRange('day', '2026-11-27')).toEqual({ from: '2026-11-27', to: '2026-11-27' });
		expect(periodRange('week', '2026-11-27')).toEqual({ from: '2026-11-23', to: '2026-11-27' }); // week starts Monday
		expect(periodRange('month', '2026-11-27')).toEqual({ from: '2026-11-01', to: '2026-11-27' });
		expect(periodRange('quarter', '2026-11-27')).toEqual({ from: '2026-10-01', to: '2026-11-27' });
		expect(periodRange('year', '2026-11-27')).toEqual({ from: '2026-01-01', to: '2026-11-27' });
	});
});

describe('sameDaysLastYear', () => {
	it('moves both dates back one year', () => {
		expect(sameDaysLastYear({ from: '2026-11-01', to: '2026-11-27' })).toEqual({ from: '2025-11-01', to: '2025-11-27' });
	});
});

describe('changeOf', () => {
	it('gives the difference and its percent, and nothing without a last-year figure', () => {
		expect(changeOf(266, 214)).toEqual({ diff: 52, pct: 0.243 });
		expect(changeOf(266, undefined)).toBeNull();
		expect(changeOf(5, 0)).toEqual({ diff: 5, pct: null });
	});
});

describe('barShare', () => {
	it('scales to a 40 percent track and never overflows it', () => {
		expect(barShare(2490, 4000)).toBeCloseTo(0.6225);
		expect(barShare(9000, 4000)).toBe(1);
	});
});
