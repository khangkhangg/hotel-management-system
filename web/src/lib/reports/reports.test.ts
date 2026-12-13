import { describe, expect, test } from 'vitest';
import { loadLocale, setLocale } from '../i18n.ts';
import { compact, holidayName, pct1, pctChange, signedCompact, stepFor, tracked } from './reports.ts';

describe('amounts in millions', () => {
	test('big amounts have no decimals, small ones two', () => {
		expect(compact(861_000_000, 'VND')).toBe('₫861M');
		expect(compact(1_670_000, 'VND')).toBe('₫1.67M');
		expect(compact(1_060_000_000, 'VND')).toBe('₫1.06B');
		expect(compact(205_000_000, 'VND')).toBe('₫205M');
	});
	test('a two decimal currency is read in whole units', () => {
		expect(compact(86_100_000_000, 'USD')).toBe('$861M');
	});
	test('an amount under a million is written in full', () => {
		expect(compact(250_000, 'VND')).toBe('₫250K');
	});
	test('a change has its sign', () => {
		expect(signedCompact(56_000_000, 'VND')).toBe('+₫56M');
		expect(signedCompact(-90_000, 'VND')).toBe('-₫90K');
		expect(signedCompact(0, 'VND')).toBe('0');
	});
});

test('a percent change is rounded and empty without a base', () => {
	expect(pctChange(861, 805)).toBe(7);
	expect(pctChange(70, 100)).toBe(-30);
	expect(pctChange(5, 0)).toBeNull();
});

test('the trend step follows the period', () => {
	expect(stepFor('day')).toEqual({ step: 'day', period: 'month' });
	expect(stepFor('week')).toEqual({ step: 'week', period: 'week' });
	for (const p of ['month', 'quarter', 'year'] as const) expect(stepFor(p).step).toBe('month');
});

test('tracked splits next months into ahead and behind last year', () => {
	const m = (month: string, pace: number) => ({ month, pace });
	expect(tracked([m('Dec', 6), m('Jan', -2), m('Feb', 14)])).toEqual({ ahead: ['Dec', 'Feb'], behind: ['Jan'] });
	expect(tracked([m('Dec', 0)])).toEqual({ ahead: ['Dec'], behind: [] });
});

describe('one decimal mark for the chosen language', () => {
	test('Vietnamese reads the millions and the percent with a comma', async () => {
		await loadLocale('vi');
		setLocale('vi');
		try {
			expect(compact(1_670_000, 'VND')).toMatch(/^1,67\sTr/);
			expect(pct1(19.5)).toBe('19,5%');
		} finally {
			setLocale('en');
		}
	});
});

describe('holiday names', () => {
	test('a holiday the language knows by name is shown by that name, any other keeps the name it came with', () => {
		const t = (k: string) => (k === 'forecast.holidayName.tet' ? 'Tết' : k);
		expect(holidayName('Tet', t)).toBe('Tết');
		expect(holidayName('Midautumn', t)).toBe('Midautumn');
	});
});
