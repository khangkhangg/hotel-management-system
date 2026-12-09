import { expect, test } from 'vitest';
import { cancelNote, cancellationTerms, planLabel, ruleLines } from './cancellation.ts';

test('a plan with no penalty is free to cancel at any time', () => {
	expect(cancellationTerms({ freeCancelUntilDays: 0, lateCancelPenalty: 'none', lateCancelPercent: 0 })).toEqual({ key: 'guest.cancel.free', params: {} });
});

test('a late cancellation charge is named with the day the free period ends', () => {
	expect(cancellationTerms({ freeCancelUntilDays: 3, lateCancelPenalty: 'first_night', lateCancelPercent: 0 })).toEqual({ key: 'guest.cancel.first_night', params: { days: 3 } });
	expect(cancellationTerms({ freeCancelUntilDays: 0, lateCancelPenalty: 'full', lateCancelPercent: 0 })).toEqual({ key: 'guest.cancel.none', params: {} });
		expect(cancellationTerms({ freeCancelUntilDays: 2, lateCancelPenalty: 'full', lateCancelPercent: 0 })).toEqual({ key: 'guest.cancel.full', params: { days: 2 } });
	expect(cancellationTerms({ freeCancelUntilDays: 7, lateCancelPenalty: 'percent', lateCancelPercent: 50 })).toEqual({ key: 'guest.cancel.percent', params: { days: 7, percent: 50 } });
});

test('a plan named like its room type shows the name once', () => {
	expect(planLabel('Standard', 'Standard')).toBe('Standard');
	expect(planLabel('standard ', 'Standard')).toBe('Standard');
	expect(planLabel('Deluxe', 'Flexible')).toBe('Deluxe Flexible');
	expect(planLabel(undefined, 'Flexible')).toBe('Flexible');
});

test('a guest who paid at the desk or by transfer is not told there is nothing to refund', () => {
	expect(cancelNote({ penalty: 0, refund: 0, hotelRefund: 5300000 })).toEqual({ key: 'manage.refundByHotel', amount: 5300000 });
	expect(cancelNote({ penalty: 0, refund: 0, hotelRefund: 0 })).toEqual({ key: 'manage.nothingToRefund' });
	expect(cancelNote({ penalty: 0, refund: 900000, hotelRefund: 0 })).toEqual({ key: 'manage.refundWill', amount: 900000 });
	expect(cancelNote({ penalty: 400000, refund: 0, hotelRefund: 0 })).toEqual({ key: 'manage.penalty', amount: 400000 });
});

test('one rule reads alone, two rules name their plans', () => {
	const t = (key: string) => key;
	const flex = { name: 'Flexible', freeCancelUntilDays: 2, lateCancelPenalty: 'full', lateCancelPercent: 0 };
	const saver = { name: 'Saver', freeCancelUntilDays: 0, lateCancelPenalty: 'full', lateCancelPercent: 0 };
	expect(ruleLines([flex, { ...flex, name: 'Plus' }], t)).toEqual(['guest.cancel.full']);
	expect(ruleLines([flex, saver], t)).toEqual(['Flexible: guest.cancel.full', 'Saver: guest.cancel.none']);
});
