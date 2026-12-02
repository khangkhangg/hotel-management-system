import { expect, test, vi } from 'vitest';
import { guestDay, guestTime, plainDates } from './monthly.ts';

test('a day reads as weekday, month and day, and carries the year only when it is not this one', () => {
	vi.useFakeTimers({ toFake: ['Date'], now: new Date('2026-12-03T00:00:00Z') });
	expect(guestDay('2026-12-17', 'en')).toBe('Thu, Dec 17');
	expect(guestDay('2031-12-17', 'en')).toBe('Wed, Dec 17, 2031');
	vi.useRealTimers();
});

test('a moment is told in the hotel time zone, in the guest language, with the zone named', () => {
	const t = guestTime('2026-12-17T10:00:00Z', 'en', 'Asia/Ho_Chi_Minh');
	expect(t).toContain('5:00 PM');
	expect(t).toMatch(/GMT\+7/);
	expect(guestTime('2026-12-17T10:00:00Z', 'en', 'America/New_York')).toContain('5:00 AM');
});

test('machine dates inside a line become the same day format as everywhere else', () => {
	expect(plainDates('Deluxe, night of 2026-12-04', 'en')).toMatch(/^Deluxe, night of \w{3}, Dec 4/);
	expect(plainDates('No dates here', 'en')).toBe('No dates here');
});
