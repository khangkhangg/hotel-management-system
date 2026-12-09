export type Service = {
	id: string;
	name: string;
	description: string;
	unit: string;
	price: number;
	needsSlot: boolean;
	leadHours: number;
	openFrom: string;
	openTo: string;
	hasPhoto: boolean;
};

export type Request = { id: string; service: string; date: string; time: string; people: number; note: string; status: 'pending' | 'confirmed' | 'declined' | 'done' | 'cancelled'; reason: string; price: number; unit: string };

const minutes = (hhmm: string) => Number(hhmm.slice(0, 2)) * 60 + Number(hhmm.slice(3, 5));
const clock = (m: number) => `${String(Math.floor(m / 60)).padStart(2, '0')}:${String(m % 60).padStart(2, '0')}`;

/** The times a guest can pick: every half hour inside the opening hours, ends included. The whole day when the hotel set no hours. */
export function slotTimes(from: string, to: string): string[] {
	const first = Math.ceil((from ? minutes(from) : 0) / 30) * 30;
	const last = to ? minutes(to) : 23 * 60 + 30;
	const out: string[] = [];
	for (let m = first; m <= last; m += 30) out.push(clock(m));
	return out;
}

/** What a request will cost: a per-person service is charged for each person who asked. */
export const askTotal = (price: number, unit: string, people: number) => (unit === 'per_person' ? price * people : price);

/** Waiting shows a clock, an answer of yes a check, and a no or a cancel an alert, so the icon agrees with the words. */
export const statusTone = (status: Request['status']): 'info' | 'warning' | 'error' => (status === 'pending' ? 'warning' : status === 'declined' || status === 'cancelled' ? 'error' : 'info');

export const stayTokenKey = (code: string) => `guest-stay-token-${code}`;

/** A stay date as a short date in the guest's language. */
export const stayDay = (date: string, locale: string) => new Intl.DateTimeFormat(locale, { weekday: 'short', day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' }).format(new Date(`${date}T00:00:00Z`));
