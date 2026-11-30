import { describe, expect, it } from 'vitest';
import { vatByRate } from './vatRates.ts';

describe('vatByRate', () => {
	it('adds the VAT of the lines that share a rate, lowest rate first', () => {
		const lines = [
			{ vat: 909, vatPercent: 10 },
			{ vat: 741, vatPercent: 8 },
			{ vat: 741, vatPercent: 8 }
		];
		expect(vatByRate(lines, 8)).toEqual([
			{ percent: 8, vat: 1482 },
			{ percent: 10, vat: 909 }
		]);
	});

	it('gives old lines, which carry no rate, the invoice rate', () => {
		expect(vatByRate([{ vat: 741, vatPercent: 0 }], 8)).toEqual([{ percent: 8, vat: 741 }]);
	});
});
