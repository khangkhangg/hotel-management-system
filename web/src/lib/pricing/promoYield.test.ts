import { describe, expect, it } from 'vitest';
import { daysOf, maskOf, signed, statusTone } from './promoYield.ts';

describe('weekday masks', () => {
	it('puts Monday on bit 0 and Sunday on bit 6', () => {
		expect(maskOf([true, true, true, true, false, false, false])).toBe(15);
		expect(maskOf([false, false, false, false, true, true, false])).toBe(48);
	});
	it('treats all seven days like no limit', () => {
		expect(maskOf([true, true, true, true, true, true, true])).toBe(0);
		expect(maskOf([false, false, false, false, false, false, false])).toBe(0);
	});
	it('reads a mask back, with 0 meaning every day', () => {
		expect(daysOf(15)).toEqual([true, true, true, true, false, false, false]);
		expect(daysOf(0)).toEqual([true, true, true, true, true, true, true]);
	});
});

describe('signed money', () => {
	const fmt = (n: number) => String(n);
	it('shows a plus for a gain and a minus for a loss', () => {
		expect(signed(1800, fmt)).toBe('+1800');
		expect(signed(-1900, fmt)).toBe('−1900');
		expect(signed(0, fmt)).toBe('0');
	});
});

describe('status tone', () => {
	it('maps each status to a badge tone', () => {
		expect(statusTone('active')).toBe('success');
		expect(statusTone('scheduled')).toBe('info');
		expect(statusTone('paused')).toBe('neutral');
		expect(statusTone('ended')).toBe('neutral');
	});
});
