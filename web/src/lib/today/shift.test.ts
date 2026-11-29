import { describe, expect, test } from 'vitest';
import { minuteOfDay, shiftState } from './shift.ts';

const shifts = [
	{ id: 'a', userId: 'u', day: '2026-11-27', start: 420, end: 900, team: 'housekeeping' },
	{ id: 'b', userId: 'u', day: '2026-11-28', start: 420, end: 900, team: 'housekeeping' }
];

describe('shiftState', () => {
	test('no shift planned today means off', () => {
		expect(shiftState(shifts, '2026-11-29', 600, false)).toEqual({ kind: 'off' });
	});
	test('before the start, after it without a clock-in, while clocked in, and after the end', () => {
		expect(shiftState(shifts, '2026-11-27', 400, false)).toEqual({ kind: 'before', start: '07:00', end: '15:00' });
		expect(shiftState(shifts, '2026-11-27', 430, false)).toEqual({ kind: 'clockin', start: '07:00', end: '15:00' });
		expect(shiftState(shifts, '2026-11-27', 430, true)).toEqual({ kind: 'on', start: '07:00', end: '15:00' });
		expect(shiftState(shifts, '2026-11-27', 901, false)).toEqual({ kind: 'over', start: '07:00', end: '15:00' });
	});
});

test('minuteOfDay reads the hotel clock, not the browser clock', () => {
	expect(minuteOfDay(new Date('2026-11-27T01:30:00Z'), 'Asia/Ho_Chi_Minh')).toBe(510);
});
