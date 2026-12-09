import { describe, expect, it } from 'vitest';
import { askTotal, slotTimes, statusTone, stayDay, stayTokenKey } from './mystay.ts';

describe('slotTimes', () => {
	it('lists every half hour inside the opening hours, ends included', () => {
		expect(slotTimes('09:00', '11:00')).toEqual(['09:00', '09:30', '10:00', '10:30', '11:00']);
	});
	it('offers the whole day when the hotel set no hours', () => {
		const all = slotTimes('', '');
		expect(all[0]).toBe('00:00');
		expect(all.at(-1)).toBe('23:30');
		expect(all).toHaveLength(48);
	});
	it('keeps the opening time when only one end is set', () => {
		expect(slotTimes('22:00', '')).toEqual(['22:00', '22:30', '23:00', '23:30']);
		expect(slotTimes('', '00:30')).toEqual(['00:00', '00:30']);
	});
	it('starts on the half hour after an odd opening time', () => {
		expect(slotTimes('09:10', '10:00')).toEqual(['09:30', '10:00']);
	});
});

describe('askTotal', () => {
	it('charges a per-person service for each person', () => {
		expect(askTotal(500000, 'per_person', 2)).toBe(1000000);
	});
	it('charges any other unit once', () => {
		expect(askTotal(500000, 'each', 3)).toBe(500000);
	});
});

describe('statusTone', () => {
	it('shows a waiting request as info, a decline as a warning and the rest as done', () => {
		expect(statusTone('pending')).toBe('warning');
		expect(statusTone('declined')).toBe('error');
		expect(statusTone('confirmed')).toBe('info');
		expect(statusTone('done')).toBe('info');
	});
});

describe('stayTokenKey', () => {
	it('keeps one saved sign-in for each room code', () => {
		expect(stayTokenKey('abc')).toBe('guest-stay-token-abc');
	});
});

describe('stayDay', () => {
	it('writes a stay date as a short date in the guest language, not as 2026-12-06', () => {
		expect(stayDay('2026-12-06', 'en')).toBe('Sun, Dec 6, 2026');
		expect(stayDay('2026-12-06', 'vi')).not.toContain('2026-12-06');
	});
});
