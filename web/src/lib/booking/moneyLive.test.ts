import { expect, test } from 'vitest';
import { applyLocale, loadLocale } from '#lib/i18n.ts';
import { currencySymbol, liveAmount, parseMoney } from './money.ts';

test('an amount is grouped while it is typed, with the decimals the currency has', () => {
	expect(liveAmount('1500000', 'VND')).toBe('1,500,000');
	expect(liveAmount('1,5000', 'VND')).toBe('15,000');
	expect(liveAmount('12.5', 'VND')).toBe('125'); // a whole-dong currency has no decimals
	expect(liveAmount('1234567', 'USD')).toBe('1,234,567');
	expect(liveAmount('1234.5', 'USD')).toBe('1,234.5');
	expect(liveAmount('1234.567', 'USD')).toBe('1,234.56');
	expect(liveAmount('1234.', 'USD')).toBe('1,234.');
	expect(liveAmount('.5', 'USD')).toBe('0.5');
	expect(liveAmount('abc', 'USD')).toBe('abc');
	expect(liveAmount('', 'USD')).toBe('');
});

test('the currency symbol is the short sign', () => {
	expect(currencySymbol('VND')).toBe('₫');
	expect(currencySymbol('USD')).toBe('$');
});

test('the parser reads what liveAmount shows, including 1,500 in a two-decimal currency', () => {
	expect(parseMoney(liveAmount('1500', 'USD'), 'USD')).toBe(150000);
	expect(parseMoney(liveAmount('1400000.5', 'USD'), 'USD')).toBe(140000050);
	expect(parseMoney(liveAmount('1500000', 'VND'), 'VND')).toBe(1500000);
});

test('a grouped amount typed in a field is read back, even without decimals', () => {
	expect(parseMoney('1,500,000', 'VND')).toBe(1500000);
	expect(parseMoney('1,500', 'USD')).toBe(150000);
	expect(parseMoney('1,234.5', 'USD')).toBe(123450);
	expect(parseMoney('abc', 'USD')).toBeNull();
});

test('every money form reads the grouped amount its field shows, in the staff language', async () => {
	expect(parseMoney(liveAmount('1500', 'USD'), 'USD')).toBe(150000);
	await loadLocale('vi');
	applyLocale('vi');
	expect(parseMoney(liveAmount('1500', 'USD'), 'USD')).toBe(150000);
	expect(parseMoney('1.500,50', 'USD')).toBe(150050);
	applyLocale('en');
});
