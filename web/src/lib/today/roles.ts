import { formatTime } from '#lib/format.ts';
import type { Role } from '#lib/nav.ts';
import type { Suggestion } from '#lib/prices/grid.ts';
import type { Item } from '#lib/team/team.ts';

// Work item kinds the front desk answers. The owner Today never lists them (docs/personas.md: the owner does not do day to day work).
export const deskKinds = ['chat', 'date_change', 'cancel_call', 'guest_care', 'arrival', 'departure', 'housekeeping_task'];

/** The one "waiting" count: work nobody has picked up yet, other than the owner's own decisions. Today, Team and the menu all say it. */
export const waitingCount = (items: Item[]) => {
	const w = items.filter((i) => i.role !== 'owner' && !i.owner);
	return { waiting: w.length, pastTarget: w.filter((i) => i.pastTarget).length };
};

/** What the owner decides, and the desk work as one count. */
export function ownerView(items: Item[]) {
	const desk = items.filter((i) => deskKinds.includes(i.kind) && i.role !== 'owner');
	return {
		needs: items.filter((i) => i.role === 'owner' && !deskKinds.includes(i.kind)),
		desk: waitingCount(desk)
	};
}

/** The block a role's Today opens with (docs/personas.md section 3). */
export const firstBlock = (role: Role) => (role === 'housekeeping' ? 'rooms' : role === 'revenue' ? 'prices' : 'needs');

type Task = { id: string; roomId: string; roomNumber: string; status: string; roomStatus?: string; assignedTo: string | null };

/** The cleaning tasks held by this person, rooms with an arrival first. */
export function myRooms(tasks: Task[], me: string, arrivals: Set<string>) {
	return tasks
		.filter((t) => t.assignedTo === me && t.status !== 'done')
		.map((t) => ({ ...t, arrives: arrivals.has(t.roomId) }))
		.sort((a, b) => Number(b.arrives) - Number(a.arrives) || a.roomNumber.localeCompare(b.roomNumber, 'en', { numeric: true }));
}

/** Changes inside the owner's floor and ceiling that move the price by 15 percent or less in one step (facts, addendum 4). */
export const safeChanges = (rows: Suggestion[]) =>
	rows.filter((s) => (s.floor === null || s.price >= s.floor) && (s.ceiling === null || s.price <= s.ceiling) && Math.abs(s.price - s.current) <= s.current * 0.15);

export type ChannelStatus = { connected: boolean; provider: string; state: string; at: string | null; message: string; fix: string };

/** A failed channel sync is the owner's row: rooms and prices on the booking sites are out of date. */
export const channelRow = (s: ChannelStatus | null): Item | null =>
	s?.state === 'error' ? { kind: 'channel_sync', id: 'channel', subject: `${s.provider}: ${s.message}`, role: 'owner', waitingMinutes: 0, pastTarget: false, money: null, owner: null, suggested: null } : null;

/** The hotel's 24 hour clock for a moment, such as "10:40". */
export const clockTime = (iso: string, timeZone: string) => formatTime(new Date(iso), timeZone);

/** Reservations whose waiting chat is past its target, from the work item list. */
export const lateChats = (items: Item[]) => new Set(items.filter((i) => i.kind === 'chat' && i.pastTarget).map((i) => i.id));
