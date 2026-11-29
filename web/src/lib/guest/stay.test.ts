import { describe, expect, it } from 'vitest';
import { bankFields, splitGuests, vatIncluded } from './stay.ts';

describe('splitGuests', () => {
	it('gives every room an adult and shares the rest in order', () => {
		expect(splitGuests(1, 2, 1)).toEqual([{ adults: 2, children: 1 }]);
		expect(splitGuests(2, 3, 1)).toEqual([{ adults: 2, children: 1 }, { adults: 1, children: 0 }]);
		expect(splitGuests(3, 3, 0)).toEqual([{ adults: 1, children: 0 }, { adults: 1, children: 0 }, { adults: 1, children: 0 }]);
	});
	it('refuses fewer adults than rooms', () => expect(splitGuests(2, 1, 0)).toBeNull());
});

describe('vatIncluded', () => {
	it('takes the tax out of a price that already has it', () => {
		expect(vatIncluded(10800, 8)).toBe(800);
		expect(vatIncluded(10000, 0)).toBe(0);
	});
});

describe('bankFields', () => {
	it('splits "Label: value" lines and keeps other lines as plain text', () => {
		expect(bankFields('Bank: ACB\nIBAN: 123 456\nPay within 24 hours')).toEqual([
			{ label: 'Bank', value: 'ACB' },
			{ label: 'IBAN', value: '123 456' },
			{ value: 'Pay within 24 hours' }
		]);
	});
	it('skips empty lines', () => expect(bankFields('\n IBAN 123 \n')).toEqual([{ value: 'IBAN 123' }]));
});
