import { expect, test } from 'vitest';
import { formatMoney, plainAmount } from './money.ts';

test('formats minor units in the currency', () => {
	expect(formatMoney(20000, 'USD')).toBe('$200.00');
	expect(formatMoney(5, 'USD')).toBe('$0.05');
	expect(formatMoney(-1500, 'USD')).toBe('-$15.00');
});

test('a currency without decimals is not divided', () => {
	expect(formatMoney(150000, 'VND')).toBe('₫150,000');
});

test('an unknown currency code still shows the amount and the code', () => {
	expect(formatMoney(1234, 'XXX')).toContain('12.34');
});

import { groupedAmount, liveQuantity, parseMoney, parseQuantity } from './money.ts';

test('typed amounts become minor units, by the currency', () => {
	expect(parseMoney('12.50', 'USD')).toBe(1250);
	expect(parseMoney('120', 'USD')).toBe(12000);
	expect(parseMoney('12,5', 'USD')).toBe(1250);
	expect(parseMoney('500000', 'VND')).toBe(500000);
	expect(parseMoney(' 40 ', 'USD')).toBe(4000);
});

test('text that is not a plain amount is refused, not guessed', () => {
	for (const bad of ['', 'abc', '1,50,0', '1.234.5', '-5', '12.345', '0', '1e3', '500.5']) {
		expect(parseMoney(bad, bad === '500.5' ? 'VND' : 'USD'), bad).toBeNull();
	}
});

test('plainAmount writes an amount the way a person types it, so it can be read back', () => {
	expect(plainAmount(24000, 'USD')).toBe('240.00');
	expect(plainAmount(150000, 'VND')).toBe('150000');
	expect(parseMoney(plainAmount(24050, 'USD'), 'USD')).toBe(24050);
});

test('thousands separators are read where they cannot be mistaken for decimals', () => {
	expect(parseMoney('1,500,000', 'VND')).toBe(1500000);
	expect(parseMoney('1.500.000', 'VND')).toBe(1500000);
	expect(parseMoney('1,500.50', 'USD')).toBe(150050);
	expect(parseMoney('1,500', 'USD')).toBe(150000);
	expect(parseMoney('1,50,000', 'VND')).toBeNull();
});

test('groupedAmount shows an amount with thousands separators and no symbol, and reads back', () => {
	expect(groupedAmount(1500000, 'VND')).toBe('1,500,000');
	expect(groupedAmount(1500000, 'USD')).toBe('15,000.00');
	expect(parseMoney(groupedAmount(1500000, 'USD'), 'USD')).toBe(1500000);
	expect(parseMoney(groupedAmount(2500000, 'VND'), 'VND')).toBe(2500000);
});

test('the page language, not the staff language, sets the number format', () => {
	expect(formatMoney(150000, 'VND', 'vi')).toContain('150.000');
	expect(formatMoney(150000, 'VND', 'en')).toContain('150,000');
});

test('quantities group thousands as you type and read back', () => {
	expect(liveQuantity('1234567')).toBe('1,234,567');
	expect(liveQuantity('1234.5')).toBe('1,234.5');
	expect(liveQuantity('12.3456')).toBe('12.345');
	expect(liveQuantity('abc')).toBe('');
	expect(parseQuantity('1,234.5')).toBe(1234.5);
	expect(parseQuantity('')).toBeNull();
});
