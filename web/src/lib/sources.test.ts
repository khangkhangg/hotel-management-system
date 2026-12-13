import { describe, expect, it } from 'vitest';
import { changePts, defaultRange, focus, millions, rangeFor, stepFor, type Report, type Source } from './sources.ts';
import { session } from './session.svelte.ts';

const src = (label: string, kind: Source['kind'], keepPerNight: number, shares: number[]): Source => ({
	key: label, label, kind, revenue: 0, share: 0, nights: 1, keep: 0, keepPerNight, cancelRate: 0,
	series: shares.map((share, i) => ({ period: `2026-0${i + 9}`, revenue: 0, share }))
});

describe('sources', () => {
	it('writes money short, in the hotel currency', () => {
		session.properties = [{ id: 'p', name: 'P', currency: 'VND', today: '2026-12-13', timeZone: 'UTC' }];
		session.activeProperty = 'p';
		expect([millions(2_651_000_000), millions(822_000_000), millions(1_770_000), millions(190_000)]).toEqual(['₫2.65B', '₫822M', '₫1.77M', '₫190K']);
	});

	it('reads the change of a share in points from the first to the last month', () => {
		expect(changePts(src('Own website', 'own', 0, [2100, 2400, 2700]))).toBe(6);
		expect(changePts(src('Booking.com', 'booking_site', 0, [3300, 3100, 2900]))).toBe(-4);
		expect(changePts(src('One month', 'own', 0, [2100]))).toBe(0);
	});

	it('starts on the first of the month two months back, and gives the period so far', () => {
		expect(defaultRange('2026-11-27')).toEqual({ from: '2026-09-01', to: '2026-11-27' });
		expect(rangeFor('week', '2026-11-27')).toEqual({ from: '2026-11-23', to: '2026-11-27' });
		expect(rangeFor('quarter', '2026-11-27').from).toBe('2026-10-01');
		expect(rangeFor('year', '2026-11-27').from).toBe('2026-01-01');
		expect(rangeFor('day', '2026-11-27')).toEqual({ from: '2026-11-27', to: '2026-11-27' });
	});

	it('steps by week for a short period and by month for a long one', () => {
		expect(stepFor('2026-11-02', '2026-11-27')).toBe('week');
		expect(stepFor('2026-09-01', '2026-11-27')).toBe('month');
	});

	it('finds who keeps most a night and how the own website compares with the booking site', () => {
		const rep = {
			sources: [src('Booking.com', 'booking_site', 1_520_000, [3300, 2900]), src('Own website', 'own', 1_710_000, [2100, 2700]), src('Front desk', 'own', 1_770_000, [1400, 1400])]
		} as Report;
		const f = focus(rep)!;
		expect([f.best.label, f.ownPts, f.gap]).toEqual(['Front desk', 6, 190_000]);
		expect(focus({ sources: [src('Front desk', 'own', 1, [1])] } as Report)).toBeNull();
	});
});
