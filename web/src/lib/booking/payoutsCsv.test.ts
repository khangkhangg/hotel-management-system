import { expect, test } from 'vitest';
import { payoutsCsv } from './payoutsCsv.ts';

const head = ['Date', 'Provider', 'Currency', 'Taken', 'Refunded', 'Net', 'Fees', 'Still to come', 'Late'];
const row = { date: '2026-11-23', provider: 'stripe', currency: 'USD', payments: 1, gross: 20000, refunds: 3000, net: 17000, imported: true, fees: 1000, stillToCome: 16000, late: 16000 };

test('the export writes amounts the way a person types them', () => {
	expect(payoutsCsv([row], head)).toBe(`${head.join(',')}\r\n2026-11-23,stripe,USD,200.00,30.00,170.00,10.00,160.00,160.00\r\n`);
});

test('a day with no imported report leaves the settlement cells empty, and zero-decimal money stays whole', () => {
	const vnd = { ...row, currency: 'VND', gross: 999999999999, refunds: 0, net: 999999999999, imported: false, fees: 0, stillToCome: 0, late: 0 };
	expect(payoutsCsv([vnd], head).split('\r\n')[1]).toBe('2026-11-23,stripe,VND,999999999999,0,999999999999,,,');
});

test('a provider name with a comma or quote is quoted', () => {
	expect(payoutsCsv([{ ...row, provider: 'Bank, "Big"' }], head).split('\r\n')[1].startsWith('2026-11-23,"Bank, ""Big""",USD')).toBe(true);
});

test('a provider name a spreadsheet would run as a formula is kept as text', () => {
	expect(payoutsCsv([{ ...row, provider: '=cmd()' }], head).split('\r\n')[1].startsWith("2026-11-23,'=cmd(),USD")).toBe(true);
});
