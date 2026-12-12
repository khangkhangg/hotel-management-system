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

// The server writes each action label in English; these are the ones it sends, keyed by that text.
const actionKeys: Record<string, string> = {
	'Take payment at check-in': 'payCheckIn', 'Take payment before checkout': 'payCheckOut', 'Call the room or charge late checkout': 'lateCheckout',
	'Contact the guest': 'contact', 'Mark as no-show': 'noShow', 'Move the booking or change the block': 'moveBlock', 'Open the room history': 'roomHistory',
	'Review the refund': 'refund', 'Open the booking': 'booking', 'Open the sync log': 'syncLog', 'Open the review queue': 'reviewQueue', 'Open the yield rules': 'yield'
};

/** The button label for an alert's action, in the staff language. An unknown label stays as the server wrote it. */
export function actionText(a: Alert): string {
	const act = a.action;
	if (!act) return '';
	if (act.kind === 'assign_room' && act.params?.roomNumber) return t('alerts.action.assignRoom', { room: String(act.params.roomNumber) });
	const key = actionKeys[act.label];
	return key ? t(`alerts.action.${key}`) : act.label;
}
