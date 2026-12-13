import { expect, test } from 'vitest';
import { formatMoney, fullMoney, roundMoney } from './money.ts';

test('from 10,000 up money is rounded to the short form with 2 decimals', () => {
	expect(formatMoney(887450000, 'VND')).toBe('₫887.45M');
	expect(formatMoney(500000, 'VND')).toBe('₫500K');
	expect(formatMoney(3375000, 'VND')).toBe('₫3.38M');
	expect(formatMoney(8874500, 'VND')).toBe('₫8.87M');
	expect(formatMoney(9999, 'VND')).toBe('₫9,999');
	expect(formatMoney(1250000, 'USD')).toBe('$12.5K');
	expect(formatMoney(999999, 'USD')).toBe('$9,999.99');
	expect(formatMoney(-500000, 'VND')).toBe('-₫500K');
	expect(roundMoney(8874500, 'VND')).toBe(formatMoney(8874500, 'VND'));
	expect(fullMoney(887450000, 'VND')).toBe('₫887,450,000');
});

test('the short form is the language’s own', () => {
	expect(formatMoney(887450000, 'VND', 'vi')).toMatch(/887,45\sTr/);
	expect(formatMoney(887450000, 'VND', 'zh-Hans')).toContain('8.87亿');
});
