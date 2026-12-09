import { formatMoney } from '#lib/booking/money.ts';
import type { Alert } from '#lib/booking/types.ts';
import { t } from '#lib/i18n.ts';

// Facts each kind needs to be written in the staff language. The server's English stays when one is missing.
const needs: Record<string, string[]> = {
	unassigned_arrival: ['guest'],
	unpaid_arrival: ['guest', 'balance', 'currency'],
	unpaid_departure: ['guest', 'balance', 'currency'],
	repeat_issue: ['room', 'tickets', 'days'],
	refund_waiting: ['amount', 'currency', 'reason'],
	booking_review: ['code', 'score'],
	price_parity: ['nights'],
	reconfirm_missing: ['name', 'code']
};

/** The sentence for an alert, built from its facts so it follows the staff language. */
export function alertText(a: Alert): string {
	const f = a.reason.facts ?? {};
	const want = needs[a.checkKind];
	if (!want || want.some((k) => f[k] === undefined || f[k] === null)) return a.reason.text;
	const cur = String(f.currency ?? '');
	return t(`alerts.text.${a.checkKind}`, { ...f, amount: typeof f.amount === 'number' ? formatMoney(f.amount, cur) : '', balance: typeof f.balance === 'number' ? formatMoney(f.balance, cur) : '' });
}
