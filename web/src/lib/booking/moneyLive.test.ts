import { expect, test } from 'vitest';
import { currencySymbol, liveAmount, parseLive } from './money.ts';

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

test('parseLive reads what liveAmount shows, including 1,500 in a two-decimal currency', () => {
	expect(parseLive(liveAmount('1500', 'USD'), 'USD')).toBe(150000);
	expect(parseLive(liveAmount('1400000.5', 'USD'), 'USD')).toBe(140000050);
	expect(parseLive(liveAmount('1500000', 'VND'), 'VND')).toBe(1500000);
});

test('a grouped amount typed in a field is read back, even without decimals', () => {
	expect(parseLive('1,500,000', 'VND')).toBe(1500000);
	expect(parseLive('1,500', 'USD')).toBe(150000);
	expect(parseLive('1,234.5', 'USD')).toBe(123450);
	expect(parseLive('abc', 'USD')).toBeNull();
});
