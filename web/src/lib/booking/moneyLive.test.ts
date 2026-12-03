import { expect, test } from 'vitest';
import { currencySymbol, liveAmount } from './money.ts';

test('an amount is grouped while it is typed, with the decimals the currency has', () => {
	expect(liveAmount('1500000', 'VND')).toBe('1,500,000');
	expect(liveAmount('1,5000', 'VND')).toBe('15,000');
	expect(liveAmount('12.5', 'VND')).toBe('125'); // a whole-dong currency has no decimals
	expect(liveAmount('1234567', 'USD')).toBe('1,234,567');
	expect(liveAmount('1234.5', 'USD')).toBe('1,234.5');
	expect(liveAmount('1234.567', 'USD')).toBe('1,234.56');
	expect(liveAmount('1234.', 'USD')).toBe('1,234.');
	expect(liveAmount('.5', 'USD')).toBe('0.5');
	expect(liveAmount('abc', 'USD')).toBe('');
	expect(liveAmount('', 'USD')).toBe('');
});

test('the currency symbol is the short sign', () => {
	expect(currencySymbol('VND')).toBe('₫');
	expect(currencySymbol('USD')).toBe('$');
});
