import { formatTime } from '#lib/format.ts';
import { weekdayLong } from '#lib/booking/dates.ts';
import { t } from '#lib/i18n.ts';

export type KitchenRoom = { room: string; included: number; ordered: number; waiting: number };
export type KitchenDish = { id: string; name: string; allergens: string[]; allergensRecorded: boolean; included: number; ordered: number; waiting: number; rooms: KitchenRoom[] };
export type KitchenAllergy = {
	room: string; guest: number; allergens: string[]; has: string[];
	conflicts: { dish: string; allergens: string[] }[]; unrecorded: string[]; changed: boolean;
};
export type KitchenServing = {
	stay: string; room: string; status: 'waiting' | 'served' | 'no_show'; by: string; notAsked: number; queued?: boolean;
	dishes: { id: string; name: string; portions: number; served: number }[]; allergies: KitchenAllergy[];
};
export type KitchenMeal = {
	serving: KitchenServing[]; closed: { kind: 'counted' | 'as_booked'; by: string; at: string } | null;
	date: string; slot: string; from: string; to: string; asOf: string;
	total: number; included: number; ordered: number; waiting: number;
	dishes: KitchenDish[]; allergies: KitchenAllergy[]; notAsked: { room: string; guests: number }[]; asked: number;
	changes: { at: string; room: string; dish: string; portions: number }[];
	next: { date: string; slot: string; portions: number } | null;
};

export const allergenList = (codes: string[]) => codes.map((c) => t(`meals.allergen.${c}`)).join(', ');
export const roomName = (room: string) => room || t('meals.kitchen.noRoom');
export const unaskedCount = (m: KitchenMeal) => m.notAsked.reduce((n, r) => n + r.guests, 0);
export const clock = (at: string, timeZone: string) => formatTime(new Date(at), timeZone);

/** The plain-words basis under a usual walk-ins line, such as "Based on the last 8 Fridays". */
export const walkInBasis = (date: string, weeks: number) => t(weeks === 1 ? 'meals.kitchen.walkInsBasisOne' : 'meals.kitchen.walkInsBasis', { n: weeks, day: weekdayLong(date) });
