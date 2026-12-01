import { plainAmount } from './money.ts';

type PayoutRow = { date: string; provider: string; currency: string; gross: number; refunds: number; net: number; imported?: boolean; fees: number; stillToCome: number; late: number };

// a leading apostrophe stops a spreadsheet from running typed text as a formula
const quote = (s: string) => {
	const safe = /^[=+\-@\t\r]/.test(s) ? `'${s}` : s;
	return /[",\r\n]/.test(safe) ? `"${safe.replaceAll('"', '""')}"` : safe;
};

/** One line per day and provider, amounts typed the way a person would. Days with no report leave the last three cells empty. */
export function payoutsCsv(rows: PayoutRow[], head: string[]): string {
	const lines = rows.map((r) => {
		const money = (n: number) => plainAmount(n, r.currency);
		const settled = r.imported ? [r.fees, r.stillToCome, r.late].map(money) : ['', '', ''];
		return [r.date, quote(r.provider), r.currency, money(r.gross), money(r.refunds), money(r.net), ...settled].join(',');
	});
	return [head.join(','), ...lines].map((l) => `${l}\r\n`).join('');
}
