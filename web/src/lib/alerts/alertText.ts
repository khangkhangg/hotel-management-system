import { formatDay } from '#lib/booking/dates.ts';
import { formatMoney } from '#lib/booking/money.ts';
import type { Alert } from '#lib/booking/types.ts';
import { has, t } from '#lib/i18n.ts';

// Facts each kind needs to be written in the staff language. The server's English stays when one is missing.
const needs: Record<string, string[]> = {
	unassigned_arrival: ['guest'],
	unpaid_arrival: ['guest', 'balance', 'currency'],
	unpaid_departure: ['guest', 'balance', 'currency'],
	repeat_issue: ['room', 'tickets', 'days'],
	refund_waiting: ['amount', 'currency', 'reason'],
	booking_review: ['code', 'score'],
	price_parity: ['nights'],
	reconfirm_missing: ['name', 'code'],
	room_not_ready: ['guest', 'time', 'room', 'roomStatus'],
	paid_late: ['code', 'held', 'currency', 'variant'], channel_trouble: ['variant', 'hours'],
	late_checkout: ['guest', 'room', 'time'],
	likely_no_show: ['guest', 'time'],
	out_of_order_clash: ['room', 'from', 'to', 'guest', 'code'],
	returning_guest: ['guest', 'lastStay'],
	tag_not_answered: ['open', 'author', 'hours', 'snippet']
};

/** A room state as part of a sentence: "dirty", "waiting for inspection". */
export const roomWord = (state: string) => (has(`roomState.${state}`) ? t(`roomState.${state}`) : state);

/** Why a room cannot take an arrival. A clean room has no state to name. */
export const notReadyText = (room: string, state: string) => (has(`roomState.${state}`) ? t('today.notReady', { room, state: roomWord(state) }) : t('today.notReadyBare', { room }));

/** The sentence for an alert, built from its facts so it follows the staff language. */
export function alertText(a: Alert): string {
	const f = a.reason.facts ?? {};
	const want = needs[a.checkKind];
	if (!want || want.some((k) => f[k] === undefined || f[k] === null)) return a.reason.text;
	const cur = String(f.currency ?? '');
	return t(`alerts.text.${a.checkKind}${f.variant ? `.${f.variant}` : ''}`, { ...f, roomStatus: roomWord(String(f.roomStatus ?? '')), held: typeof f.held === 'number' ? formatMoney(f.held, cur) : '', amount: typeof f.amount === 'number' ? formatMoney(f.amount, cur) : '', balance: typeof f.balance === 'number' ? formatMoney(f.balance, cur) : '', from: typeof f.from === 'string' ? formatDay(f.from) : '', to: typeof f.to === 'string' ? formatDay(f.to) : '', lastStay: typeof f.lastStay === 'string' ? formatDay(f.lastStay) : '' });
}
