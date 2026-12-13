import { t } from '#lib/i18n.ts';
import { session } from '#lib/session.svelte.ts';
import type { CalendarData, Room, Stay } from '#lib/booking/types.ts';

// What the front desk works from today (docs/target-model.md 4.1): one row per guest who needs the desk now,
// with every reason in it, then who is still to arrive, who is in the house, rooms not ready and the money to collect.
export type Waiting = { reservationId: string; guest: string; last: string; lastAt: string };
export type Reason =
	| { kind: 'no_room' }
	| { kind: 'owes'; amount: number }
	| { kind: 'not_ready'; room: string; state: string }
	| { kind: 'leaves_owing'; amount: number }
	| { kind: 'waiting'; minutes: number; text: string; late?: true };
// What the row's button does: open the stay to assign a room, to finish check-in, or to settle; or open the reply.
export type NeedRow = { reservationId: string; guest: string; reasons: Reason[]; stay: Stay | null; open: 'assign' | 'checkin' | 'money' | 'reply' };
export type Today = {
	needs: NeedRow[];
	arriving: Stay[];
	inHouse: Stay[];
	notReady: { stay: Stay; room: Room }[];
	collect: { amount: number; guests: number; currency: string; stays: Stay[] };
	owedOpen: number; // all open stays, arrivals included
};

const ready = (status: string) => status === 'clean' || status === 'inspect';

export function buildToday(data: CalendarData, waiting: Waiting[], today: string, now: Date, late = new Set<string>()): Today {
	const room = (s: Stay) => data.rooms.find((r) => r.id === s.roomId);
	const open = (s: Stay) => s.status === 'confirmed' || s.status === 'pending';
	const arrivals = data.stays.filter((s) => open(s) && s.from === today);
	// A guest who leaves today is still in the house until they check out.
	const inHouse = data.stays
		.filter((s) => s.status === 'checked_in' && s.from <= today && s.to >= today)
		.sort((a, b) => a.to.localeCompare(b.to) || a.guestName.localeCompare(b.guestName));
	const minutes = (w: Waiting) => Math.max(0, Math.floor((now.getTime() - new Date(w.lastAt).getTime()) / 60000));

	const rows = new Map<string, NeedRow>();
	const row = (id: string, guest: string, stay: Stay | null, firstOpen: NeedRow['open']) => {
		let r = rows.get(id);
		if (!r) rows.set(id, (r = { reservationId: id, guest, reasons: [], stay, open: firstOpen }));
		return r;
	};
	const notReady: Today['notReady'] = [];
	const arriving: Stay[] = [];
	for (const s of arrivals) {
		const owed = s.balance ?? 0;
		const rm = room(s);
		const reasons: Reason[] = [];
		if (!s.roomId) reasons.push({ kind: 'no_room' });
		else if (rm && !ready(rm.status)) {
			reasons.push({ kind: 'not_ready', room: rm.number, state: rm.status });
			notReady.push({ stay: s, room: rm });
		}
		if (owed > 0) reasons.push({ kind: 'owes', amount: owed });
		if (reasons.length === 0) arriving.push(s);
		else row(s.reservationId, s.guestName, s, s.roomId ? 'checkin' : 'assign').reasons.push(...reasons);
	}
	for (const s of inHouse) {
		const owed = s.balance ?? 0;
		if (s.to === today && owed > 0) row(s.reservationId, s.guestName, s, 'money').reasons.push({ kind: 'leaves_owing', amount: owed });
	}
	for (const w of waiting) {
		const stay = data.stays.find((s) => s.reservationId === w.reservationId) ?? null;
		const r = row(w.reservationId, w.guest, stay, 'reply');
		r.reasons.push({ kind: 'waiting', minutes: minutes(w), text: w.last, ...(late.has(w.reservationId) ? { late: true as const } : {}) });
	}
	const waited = (r: NeedRow) => r.reasons.find((x) => x.kind === 'waiting');
	const needs = [...rows.values()].sort((a, b) => {
		const more = b.reasons.length - a.reasons.length;
		if (more) return more;
		const aStay = a.reasons.some((x) => x.kind !== 'waiting') ? 1 : 0;
		const bStay = b.reasons.some((x) => x.kind !== 'waiting') ? 1 : 0;
		if (aStay !== bStay) return bStay - aStay;
		const aw = waited(a), bw = waited(b);
		return (bw?.kind === 'waiting' ? bw.minutes : 0) - (aw?.kind === 'waiting' ? aw.minutes : 0);
	});

	// "Guests here" are those checked in; every open stay also counts the arrivals still to come.
	// Both add up whole balances, not only what is due today.
	const whole = (s: (typeof inHouse)[number]) => s.fullBalance ?? s.balance ?? 0;
	const owing = inHouse.filter((s) => whole(s) > 0);
	const owedOpen = [...arrivals, ...inHouse].reduce((sum, s) => sum + Math.max(whole(s), 0), 0);
	const collect = { amount: owing.reduce((sum, s) => sum + whole(s), 0), guests: owing.length, currency: owing[0]?.currency ?? session.currency, stays: owing };
	return { needs, arriving, inHouse, notReady, collect, owedOpen };
}

// How long a guest has waited, in the unit a person would say it in.
export function formatWait(minutes: number): string {
	if (minutes < 60) return t('wait.minutes', { n: minutes });
	if (minutes < 48 * 60) return t('wait.hours', { n: Math.round(minutes / 60) });
	return t('wait.days', { n: Math.round(minutes / 1440) });
}

// Booked to leave today and still here, or checked out today.
export const departsToday = (s: Stay, today: string) =>
	!s.leftEarlier && (s.leftToday || (s.to === today && (s.status === 'checked_in' || s.status === 'checked_out')));

/** Who leaves today: how many are gone and how many are still here (the desk board's Leaving line). */
export const leavingToday = (data: CalendarData, today: string) => {
	const l = data.stays.filter((s) => departsToday(s, today));
	const gone = l.filter((s) => s.status === 'checked_out').length;
	return { gone, total: l.length, stillHere: l.length - gone };
};

/** One row per guest leaving today: guests still in the house first, then those already gone. leaveAt is the property's check-out time. */
export const leavingRows = (data: CalendarData, today: string, leaveAt: string) =>
	data.stays
		.filter((s) => departsToday(s, today))
		// key is the room stay, because one booking with two rooms gives two rows with the same reservation id.
		.map((s) => ({ key: s.id, id: s.reservationId,guest: s.guestName, room: data.rooms.find((r) => r.id === s.roomId)?.number ?? '', leaveAt, gone: s.status === 'checked_out', owed: s.balance ?? 0 }))
		.sort((x, y) => Number(x.gone) - Number(y.gone) || x.room.localeCompare(y.room));

/** Guests who left and owe nothing are already counted in the line above the list; only the rest need a row. */
export const leavingShown = <T extends { gone: boolean; owed: number }>(rows: T[]) => rows.filter((r) => !r.gone || r.owed > 0);
