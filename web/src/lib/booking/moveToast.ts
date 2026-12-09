import { formatDay } from '#lib/booking/dates.ts';
import { t } from '#lib/i18n.ts';

/** What the toast says after a stay is moved on the calendar: who, which room, which nights, and the price change. */
export function movedText(guest: string, roomNumber: string, span: { from: string; to: string }, price: string): string {
	const room = roomNumber ? `${t('calendar.moveRoom', { number: roomNumber })}, ` : '';
	return `${guest}: ${room}${t('common.dayRange', { from: formatDay(span.from), to: formatDay(span.to) })}.${price}`;
}
