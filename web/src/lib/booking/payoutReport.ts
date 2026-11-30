import { parseMoney } from './money.ts';

const needed = ['reference', 'forDate', 'expectedOn', 'amount', 'fee'];

// shortcut: no quoted cells or thousand separators, use a CSV reader once a provider's own file is read directly
export function payoutReport(text: string, currency: string) {
	const [head, ...rows] = text.trim().split(/\r?\n/).map((l) => l.split(',').map((c) => c.trim()));
	if (!needed.every((k) => head.includes(k)) || !rows.length) return { badLine: 1 };
	const lines = [];
	for (const [i, row] of rows.entries()) {
		const cell = (k: string) => row[head.indexOf(k)] ?? '';
		const money = (k: string) => (/^0([.]0+)?$/.test(cell(k)) ? 0 : parseMoney(cell(k), currency));
		const amount = money('amount');
		const fee = money('fee');
		if (row.length !== head.length || amount === null || fee === null) return { badLine: i + 2 };
		lines.push({ reference: cell('reference'), kind: cell('kind'), forDate: cell('forDate'), expectedOn: cell('expectedOn'), paidOn: cell('paidOn') || null, amount, fee });
	}
	return { lines };
}
