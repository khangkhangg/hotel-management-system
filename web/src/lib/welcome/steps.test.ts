import { expect, test } from 'vitest';
import { nextStep, opensWizard, prevStep, roomNumbers, startAt, stepIds, stepNumber } from './steps.ts';

test('only a started, unfinished wizard sends the owner there', () => {
	const p = { started: true, step: 'basics' as const, skipped: [], done: false };
	expect(opensWizard(p)).toBe(true);
	expect(opensWizard({ ...p, done: true })).toBe(false);
	expect(opensWizard({ ...p, started: false })).toBe(false); // an older hotel
});

test('steps go forward and back, and stop at both ends', () => {
	expect(nextStep('basics')).toBe('rooms');
	expect(nextStep('golive')).toBe('golive');
	expect(prevStep('rooms')).toBe('basics');
	expect(prevStep('basics')).toBe('basics');
	expect(stepNumber('golive')).toBe(stepIds.length);
});

test('the address can ask for a step, else the saved one opens', () => {
	expect(startAt('prices', 'basics')).toBe('prices');
	expect(startAt('nope', 'payments')).toBe('payments');
	expect(startAt(null, 'contact')).toBe('contact');
});

test('rooms are numbered from a start number', () => {
	expect(roomNumbers(101, 3)).toEqual(['101', '102', '103']);
	expect(roomNumbers(1, 0)).toEqual([]);
});
