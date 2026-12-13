import { afterEach, describe, expect, test } from 'vitest';
import { applyLocale, loadLocale } from '#lib/i18n.ts';
import { guestsText, meterText, sourceName, stayText } from './stayText.ts';

afterEach(() => applyLocale('en'));

// Intl puts thin and no-break spaces round the dash
const plain = (s: string) => s.replace(/\s/g, ' ');

describe('stay summary in English', () => {
	test('range, nights and guests', () => {
		expect(plain(stayText('2026-12-03', '2026-12-05', 2))).toBe('Dec 3 – 5 (2 nights)');
		expect(plain(stayText('2026-12-03', '2026-12-04', 1))).toBe('Dec 3 – 4 (1 night)');
		// a booking that lists no nights still counts them from its dates, and never says 0
		expect(plain(stayText('2026-12-03', '2026-12-05', 0))).toBe('Dec 3 – 5 (2 nights)');
		expect(plain(stayText('2026-12-03', '2026-12-03', 0))).toBe('Dec 3');
		expect(guestsText(2, 0)).toBe('2 adults');
		expect(guestsText(1, 1)).toBe('1 adult, 1 child');
		expect(guestsText(2, 3)).toBe('2 adults, 3 children');
	});
	test('a source reads as a name, an unknown one stays as typed', () => {
		expect(sourceName('direct')).toBe('Direct');
		expect(sourceName('walk_in')).toBe('Walk-in');
		expect(sourceName('acme_travel')).toBe('Acme travel');
		expect(sourceName('Texas Comptroller')).toBe('Texas Comptroller');
	});
});

describe.each([
	['vi', '3 – 5 thg 12 (2 đêm)', '2 người lớn', '1 người lớn, 1 trẻ em', 'Trực tiếp'],
	['es', '3–5 dic (2 noches)', '2 adultos', '1 adulto, 1 niño', 'Directo'],
	['pt', '3 – 5 de dez. (2 noites)', '2 adultos', '1 adulto, 1 criança', 'Direto'],
])('stay summary in %s', (code, range, adults, mixed, direct) => {
	test('goes through the language and the locale date format', async () => {
		await loadLocale(code);
		applyLocale(code);
		expect(plain(stayText('2026-12-03', '2026-12-05', 2))).toBe(range);
		expect(guestsText(2, 0)).toBe(adults);
		expect(guestsText(1, 1)).toBe(mixed);
		expect(sourceName('direct')).toBe(direct);
	});
});

test('Chinese has the words too', async () => {
	await loadLocale('zh-Hans');
	applyLocale('zh-Hans');
	expect(stayText('2026-12-03', '2026-12-05', 2)).toContain('2 晚');
	expect(guestsText(2, 1)).toContain('成人');
	expect(sourceName('direct')).not.toBe('Direct');
});

test('a booking sent without a source shows no name instead of crashing', () => {
	expect(sourceName(undefined)).toBe('');
});

test('a stored source reads as a name', () => {
	expect(['booking_com', 'agoda', 'acme_travel', 'website', 'My Friend'].map(sourceName)).toEqual(['Booking.com', 'Agoda', 'Acme travel', 'Booking page', 'My Friend']);
});

test('a meter line is written in the staff language, and other text stays as it is', async () => {
	await loadLocale('vi');
	applyLocale('vi');
	expect(meterText('Electricity, 145 kWh, read 2026-12-01')).toMatch(/^Điện, 145 kWh, ghi ngày /);
	expect(meterText('Parking')).toBe('Parking');
});
