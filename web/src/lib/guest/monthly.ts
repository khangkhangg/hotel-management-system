// What the server tells a guest about a long stay (api/internal/guestbooking/longstay.go and bills.go).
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
export const guestDay = (iso: string, locale: string): string =>
	new Intl.DateTimeFormat(locale, { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' }).format(new Date(`${iso.slice(0, 10)}T00:00:00Z`));

/** The day before an ISO day. */
export const dayBefore = (iso: string): string => new Date(Date.parse(`${iso}T00:00:00Z`) - 86400000).toISOString().slice(0, 10);
