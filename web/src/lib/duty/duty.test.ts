import { describe, expect, test } from 'vitest';
import { clockTime, earlyMinutes, hoursText, isVietnamese, kioskStale, textFor } from './duty.ts';
import enAll from '../../../messages/en.json';

describe('duty helpers', () => {
	test('a time is shown in the hotel time zone, on 24 hours', () => {
		expect(clockTime('2026-11-27T00:00:00Z', 'Asia/Ho_Chi_Minh')).toBe('07:00');
		expect(clockTime('2026-11-27T08:05:00Z', 'UTC')).toBe('08:05');
	});

	test('minutes read as minutes, then as hours', () => {
		expect(hoursText(38)).toBe('38 min');
		expect(hoursText(240)).toBe('4 h');
		expect(hoursText(95)).toBe('1 h 35 min');
	});

	test('leaving early counts the minutes before the planned end', () => {
		const now = new Date('2026-11-27T04:00:00Z');
		expect(earlyMinutes(now, '2026-11-27T08:00:00Z')).toBe(240);
		expect(earlyMinutes(now, '2026-11-27T03:00:00Z')).toBe(0);
		expect(earlyMinutes(now, '2026-11-27T04:10:00Z')).toBe(0); // 10 minutes is not early
	});

	test('the first language of a person picks the phone text', () => {
		expect(isVietnamese(['vi', 'en'])).toBe(true);
		expect(isVietnamese(['en', 'vi'])).toBe(false);
		expect(isVietnamese([])).toBe(false);
	});

	test('Vietnamese text falls back to English for a key it lacks', () => {
		expect(textFor('vi')('duty.clockIn')).toBe('Vào ca');
		expect(textFor('vi')('kiosk.title')).toBe('Desk kiosk');
		expect(textFor('en')('duty.clockIn')).toBe('Clock in');
		expect(textFor('vi')('duty.clockedIn', { time: '07:00' })).toBe('Đã vào ca lúc 07:00');
	});

	test('someone is stale when the planned end has passed', () => {
		expect(kioskStale({ clocked: true, overdue: true })).toBe(true);
		expect(kioskStale({ clocked: true, overdue: false })).toBe(false);
		expect(kioskStale({ clocked: false, overdue: true })).toBe(false);
	});
});

describe('Vietnamese duty words', () => {
	test('has every duty key of the staff English file', () => {
		const en = Object.keys(enAll).filter((k) => k.startsWith('duty.'));
		for (const k of en) expect(textFor('vi')(k), k).not.toBe(enAll[k as keyof typeof enAll]);
	});
});
