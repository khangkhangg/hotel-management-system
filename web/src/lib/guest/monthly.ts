// What the server tells a guest about a long stay (api/internal/guestbooking/longstay.go and bills.go).
import { translate } from './locale.ts';

export type Monthly = {
	model: string;
	includes: string;
	rent: number;
	cleaningFee: number;
	deposit: number;
	extras: { name: string; price: number }[];
	today: number;
	stayCost: number;
	periods: { from: string; to: string; dueOn: string; amount: number }[];
	freeCancelDays: number;
	lateCancelCost: string;
	noticeDays: number;
	graceDays: number;
	lateFee: number;
	lateFeePercent: number;
	depositReturnDays: number;
	reference?: string;
	payBy?: string;
};

export type Bill = {
	id: string;
	from: string;
	to: string;
	dueOn: string;
	status: 'open' | 'late' | 'paid';
	daysLate: number;
	total: number;
	owed: number;
	reference: string;
	metersMissing: boolean;
	sentOn?: string;
	lateFee?: number;
	lateFeeFrom?: string;
	lines: { description: string; amount: number }[];
};

export type Bills = {
	currency: string;
	room?: string;
	bankDetails: string;
	bills: Bill[];
	upcoming: number;
	deposit: { held: number; taken: number; applied: number; returned: number; returnDays: number; refundBy?: string };
	cancel?: { keep: number; back: number; owe: number };
	notice?: { days: number; moveOut?: string };
};

/** A day as guests read it, such as "Dec 1, 2026". */
/** One day format for every guest screen: "Thu, Dec 17", with the year only when it is not this year. */
export const guestDay = (iso: string, locale: string): string => {
	const d = new Date(`${iso.slice(0, 10)}T00:00:00Z`);
	const year = d.getUTCFullYear() === new Date().getUTCFullYear() ? {} : { year: 'numeric' as const };
	return new Intl.DateTimeFormat(locale, { weekday: 'short', day: 'numeric', month: 'short', ...year, timeZone: 'UTC' }).format(d);
};

/** A moment in the hotel's time zone, in the guest's language, with the zone named. */
export const guestTime = (iso: string, locale: string, zone: string): string =>
	new Intl.DateTimeFormat(locale, { weekday: 'short', day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit', timeZoneName: locale.startsWith('vi') ? 'short' : 'long', timeZone: zone || 'UTC' }).format(new Date(iso));

/** Whole hours until a moment, rounded up, and never below 0. */
export const hoursLeft = (iso: string, now = Date.now()): number => Math.max(0, Math.ceil((Date.parse(iso) - now) / 3600000));

/** Machine dates inside a server line ("night of 2026-12-04") read like every other day on the page. */
export const plainDates = (text: string, locale: string): string =>
	text
		.replace(/, (?=night of \d)/g, () => translate(locale, 'guest.comma'))
		.replace(/night of (\d{4}-\d{2}-\d{2})/g, (_, d) => translate(locale, 'guest.nightOf', { date: guestDay(d, locale) }))
		.replace(/\b\d{4}-\d{2}-\d{2}\b/g, (d) => guestDay(d, locale));

/** The day before an ISO day. */
export const dayBefore = (iso: string): string => new Date(Date.parse(`${iso}T00:00:00Z`) - 86400000).toISOString().slice(0, 10);
