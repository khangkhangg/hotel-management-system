import { expect, test } from 'vitest';
import { formatClock, formatWhen, dateFormat, hotelDay, numberFormat } from './format.ts';
import { session } from './session.svelte.ts';
import { dictionaries, locales, applyLocale } from './i18n.ts';

test('a missing time reads as Never', () => {
	expect(formatWhen(null)).toBe('Never');
});

test('a time reads as a short date and time', () => {
	expect(formatWhen('2026-11-22T08:30:00Z', 'UTC')).toBe('Nov 22, 2026, 8:30 AM');
});

test('a time that is not a date is shown as it came', () => {
	expect(formatWhen('soon')).toBe('soon');
});

test('the bar clock reads in the hotel time zone, not the browser one', () => {
	const at = new Date('2026-11-22T20:30:00Z');
	expect(formatClock(at, 'Asia/Ho_Chi_Minh')).toBe('Mon 3:30 AM');
	expect(formatClock(at, 'America/New_York')).toBe('Sun 3:30 PM');
});

test('dates and numbers follow the chosen staff language', () => {
	dictionaries.de = {};
	locales.push({ code: 'de', name: 'Deutsch', reviewed: false });
	expect(numberFormat().format(1234.5)).toBe('1,234.5');
	applyLocale('de');
	expect(numberFormat().format(1234.5)).toBe('1.234,5');
	expect(dateFormat({ month: 'long', timeZone: 'UTC' }).format(new Date('2026-03-05T00:00:00Z'))).toBe('März');
	applyLocale('en');
	locales.pop();
	delete dictionaries.de;
});

test('without a zone a time reads in the hotel time zone, and so does its day', () => {
	session.properties = [{ id: 'p', name: 'H', currency: 'VND', today: '2026-12-13', timeZone: 'Pacific/Auckland' }];
	session.activeProperty = 'p';
	expect(formatWhen('2026-12-12T21:28:00Z')).toBe('Dec 13, 2026, 10:28 AM');
	expect(hotelDay('2026-12-12T21:28:00Z')).toBe('2026-12-13');
	session.properties = [];
	session.activeProperty = null;
});
