import { describe, expect, it } from 'vitest';
import { bankFields, splitGuests, vatForStay, vatIncluded } from './stay.ts';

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
	it('splits one line on the commas that start a new label', () => {
		expect(bankFields('Bank: Vietcombank, Account name: Sunrise Hotel Co., Ltd, Account number: 0123 456 789')).toEqual([
			{ label: 'Bank', value: 'Vietcombank' },
			{ label: 'Account name', value: 'Sunrise Hotel Co., Ltd' },
			{ label: 'Account number', value: '0123 456 789' }
		]);
		expect(bankFields('Pay by Friday, thank you')).toEqual([{ value: 'Pay by Friday, thank you' }]);
	});
	it('skips empty lines', () => expect(bankFields('\n IBAN 123 \n')).toEqual([{ value: 'IBAN 123' }]));
});

describe('vatForStay', () => {
	const tet = [{ from: '2027-02-05', to: '2027-02-09', percent: 10 }];
	it('uses the usual rate for nights outside every period', () => {
		expect(vatForStay(10800, '2027-01-10', '2027-01-12', 8, tet)).toEqual({ amount: 800, rates: [8] });
	});
	it('uses the period rate for a night inside it, both ends included', () => {
		expect(vatForStay(11000, '2027-02-05', '2027-02-07', 8, tet)).toEqual({ amount: 1000, rates: [10] });
		expect(vatForStay(11000, '2027-02-09', '2027-02-10', 8, tet).rates).toEqual([10]);
		expect(vatForStay(11000, '2027-02-10', '2027-02-11', 8, tet).rates).toEqual([8]);
	});
	it('shares the total equally over the nights and lists each rate once, in order', () => {
		const r = vatForStay(21800, '2027-02-04', '2027-02-06', 8, tet);
		expect(r).toEqual({ amount: Math.round(10900 * 8 / 108) + Math.round(10900 * 10 / 110), rates: [8, 10] });
	});
});
