import { expect, test } from 'vitest';
import { payoutReport } from './payoutReport.ts';

test('a report becomes lines in the smallest unit, and a zero fee stays zero', () => {
	const text = 'reference,kind,forDate,expectedOn,paidOn,amount,fee\r\npo_1,,2026-11-23,2026-11-25,,170.00,0\r\ninv_2,commission,2026-11-01,2026-12-05,2026-12-04,450,1.5\r\n';
	expect(payoutReport(text, 'USD')).toEqual({
		lines: [
			{ reference: 'po_1', kind: '', forDate: '2026-11-23', expectedOn: '2026-11-25', paidOn: null, amount: 17000, fee: 0 },
			{ reference: 'inv_2', kind: 'commission', forDate: '2026-11-01', expectedOn: '2026-12-05', paidOn: '2026-12-04', amount: 45000, fee: 150 }
		]
	});
});

test('a missing column or a bad amount names the line', () => {
	expect(payoutReport('reference,amount\npo_1,5', 'USD')).toEqual({ badLine: 1 });
	expect(payoutReport('reference,forDate,expectedOn,amount,fee\npo_1,2026-11-23,2026-11-25,1.000.000,0', 'VND')).toEqual({ badLine: 2 });
});
