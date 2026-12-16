// The price grid: pure helpers for the selection, its effect and the suggestion lines.
import { formatMoney } from '#lib/booking/money.ts';

/** The most one night may cost in the panels, in minor units. The server accepts more, but nobody sells a room for this much. */
export const MAX_NIGHT_PRICE = 1e9;

export type Day = { date: string; price: number | null; sold: number; total: number; closed: boolean; minStay: number };
export type Row = { ratePlanId: string; ratePlanName: string; roomTypeId: string; roomType: string; floor: number | null; ceiling: number | null;  lowest: number | null; days: Day[] };
export type Cell = { row: number; col: number };
export type Suggestion = {
	date: string; ratePlanId: string; ratePlanName: string; roomType: string; current: number; price: number; occupancy: number;
	competitor: number | null; reasons: string[]; held: string; confidence?: 'high' | 'medium' | 'low'; sold: number; floor: number | null; ceiling: number | null;
};

export const cellKey = (ratePlanId: string, date: string) => `${ratePlanId}|${date}`;

/** Every cell in the block between two corners, in whichever direction it was dragged. */
export function rectangle(rows: Row[], a: Cell, b: Cell): Set<string> {
	const out = new Set<string>();
	for (let r = Math.min(a.row, b.row); r <= Math.max(a.row, b.row); r++)
		for (let c = Math.min(a.col, b.col); c <= Math.max(a.col, b.col); c++) {
			const day = rows[r]?.days[c];
			if (day) out.add(cellKey(rows[r].ratePlanId, day.date));
		}
	return out;
}

export type Effect = {
	nights: number; types: string[]; oldLow: number | null; oldHigh: number | null;
	delta: number; // revenue change at the rooms already sold on those nights, minor units
	outside: { type: string; kind: 'min' | 'max'; limit: number } | null;
};

/** What setting the selection to one price does, said before it is saved. */
export function effect(rows: Row[], keys: Set<string>, price: number | null): Effect {
	const e: Effect = { nights: 0, types: [], oldLow: null, oldHigh: null, delta: 0, outside: null };
	for (const row of rows)
		for (const d of row.days) {
			if (!keys.has(cellKey(row.ratePlanId, d.date))) continue;
			e.nights++;
			if (!e.types.includes(row.roomType)) e.types.push(row.roomType);
			if (d.price !== null) {
				e.oldLow = e.oldLow === null ? d.price : Math.min(e.oldLow, d.price);
				e.oldHigh = e.oldHigh === null ? d.price : Math.max(e.oldHigh, d.price);
				if (price !== null) e.delta += (price - d.price) * d.sold;
			}
			if (price !== null && !e.outside) {
				if (row.ceiling !== null && price > row.ceiling) e.outside = { type: row.roomType, kind: 'max', limit: row.ceiling };
				else if (row.floor !== null && price < row.floor) e.outside = { type: row.roomType, kind: 'min', limit: row.floor };
			}
		}
	return e;
}

/** "$120", and "$120.50" when there are cents. */
export const plainMoney = (amount: number, currency: string) => formatMoney(amount, currency).replace(/\.00$/, '');
export const signedMoney = (amount: number, currency: string) => `${amount < 0 ? '-' : '+'}${plainMoney(Math.abs(amount), currency)}`;

type Say = (key: string, params?: Record<string, string | number>) => string;

/** The first line of the panel: what the change does, said before it is saved. */
export function effectLine(e: Effect, price: number | null, currency: string, say: Say): string {
	const nights = say(e.nights === 1 ? 'priceGrid.nights.one' : 'priceGrid.nights.many', { n: e.nights });
	const room = e.types.length === 1 ? e.types[0] : say('priceGrid.effect.types', { count: e.types.length });
	if (price === null) return say('priceGrid.effect.pick', { nights, room });
	const to = plainMoney(price, currency);
	if (e.oldLow === null || e.oldHigh === null) return say('priceGrid.effect.fresh', { nights, room, to });
	const delta = e.delta === 0 ? say('priceGrid.effect.zero') : signedMoney(e.delta, currency);
	if (e.oldLow === e.oldHigh) return say('priceGrid.effect.same', { nights, room, from: plainMoney(e.oldLow, currency), to, delta });
	return say('priceGrid.effect.varied', { nights, room, low: plainMoney(e.oldLow, currency), high: plainMoney(e.oldHigh, currency), to, delta });
}

export const changes =(keys: Set<string>, price: number) =>
	[...keys].map((k) => {
		const [ratePlanId, date] = k.split('|');
		return { ratePlanId, date, price };
	});

const nextDay = (d: string) => new Date(Date.parse(`${d}T00:00:00Z`) + 86400000).toISOString().slice(0, 10);

export type Group = { key: string; roomType: string; from: string; to: string; nights: Suggestion[]; current: number; price: number; reasons: string[]; held: string };

/** Nights next to each other that get the same change are one line, so a quiet month reads as a few lines and not sixty. */
export function groupRuns(list: Suggestion[]): Group[] {
	const out: Group[] = [];
	for (const s of [...list].sort((a, b) => (a.ratePlanId === b.ratePlanId ? a.date.localeCompare(b.date) : a.ratePlanId.localeCompare(b.ratePlanId)))) {
		const last = out[out.length - 1];
		if (last && last.nights[0].ratePlanId === s.ratePlanId && last.current === s.current && last.price === s.price && last.reasons.join() === s.reasons.join() && nextDay(last.to) === s.date) {
			last.to = s.date;
			last.nights.push(s);
		} else out.push({ key: `${s.ratePlanId}|${s.date}`, roomType: s.roomType, from: s.date, to: s.date, nights: [s], current: s.current, price: s.price, reasons: s.reasons, held: s.held });
	}
	return out.sort((a, b) => a.from.localeCompare(b.from) || a.roomType.localeCompare(b.roomType));
}

/** Revenue change if these suggestions are applied, at the rooms already sold. */
export const suggestionEffect = (list: Suggestion[]) => list.reduce((sum, s) => sum + (s.price - s.current) * s.sold, 0);

/** What a new price earns if the rooms still unsold on that night sell at it. */
export const leftEffect = (day: { price: number | null; sold: number; total: number }, price: number) => {
	const left = day.total - day.sold;
	return { left, delta: day.price === null ? 0 : (price - day.price) * left };
};

/** Rooms sold and on sale across every room type on one night. */
export function hotelTotals(rows: Row[], date: string) {
	let sold = 0, total = 0;
	const seen = new Set<string>(); // each rate plan of a room type repeats that type's rooms
	for (const r of rows) {
		if (seen.has(r.roomTypeId)) continue;
		seen.add(r.roomTypeId);
		const d = r.days.find((x) => x.date === date);
		if (d) { sold += d.sold; total += d.total; }
	}
	return { sold, total, percent: total ? Math.round((sold / total) * 100) : 0 };
}
