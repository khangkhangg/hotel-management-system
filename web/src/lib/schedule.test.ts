import { describe, expect, test } from 'vitest';
import { loadLocale, setLocale } from './i18n.ts';
import { clock, hours, mondayOf, nextMonday, dayParts, place, span, weekDay } from './schedule.ts';

describe('schedule', () => {
	test('minutes read as hours, with a half when there is one', () => {
		expect(hours(960)).toBe('16 h');
		expect(hours(570)).toBe('9.5 h');
		expect(hours(0)).toBe('0 h');
	});

	test('times read as the hour, minutes only when needed', () => {
		expect(clock(420)).toBe('07');
		expect(clock(1320)).toBe('22');
		expect(clock(450)).toBe('07:30');
		expect(span(420, 900)).toBe('07:00 to 15:00');
	});

	test('a shift sits on the 06 to 22 track by its share of the day', () => {
		expect(place(360, 1320)).toEqual({ start: 0, size: 100 });
		expect(place(420, 900)).toEqual({ start: 6.25, size: 50 });
		// Night hours outside the track are cut off at its edges.
		expect(place(0, 480)).toEqual({ start: 0, size: 12.5 });
	});

	test('weeks start on Monday', () => {
		expect(mondayOf('2026-12-03')).toBe('2026-11-30');
		expect(mondayOf('2026-11-30')).toBe('2026-11-30');
		expect(mondayOf('2026-12-06')).toBe('2026-11-30');
		expect(nextMonday('2026-11-27')).toBe('2026-11-30');
		expect(nextMonday('2026-11-30')).toBe('2026-12-07');
	});

	test('days read the way the hotel says them', () => {
		expect(weekDay('2026-11-30')).toBe('Mon, Nov 30');
	});
});

test('days and spans follow the staff language', async () => {
	await loadLocale('vi');
	setLocale('vi');
	try {
		expect(weekDay('2026-11-30')).not.toContain('Mon');
		expect(weekDay('2026-11-30')).toContain('30');
		expect(span(420, 900)).toBe('07:00 đến 15:00');
		expect(dayParts('2026-11-30').number).toBe('30');
	} finally {
		setLocale('en');
	}
});
