import type { Role } from '#lib/nav.ts';
import type { Suggestion } from '#lib/prices/grid.ts';
import type { Item } from '#lib/team/team.ts';

// Work item kinds the front desk answers. The owner Today never lists them (docs/personas.md: the owner does not do day to day work).
export const deskKinds = ['chat', 'date_change', 'cancel_call', 'guest_care', 'arrival', 'departure', 'housekeeping_task'];

/** What the owner decides, and the desk work as one count. */
export function ownerView(items: Item[]) {
	const desk = items.filter((i) => deskKinds.includes(i.kind) && i.role !== 'owner');
	return {
		needs: items.filter((i) => i.role === 'owner' && !deskKinds.includes(i.kind)),
		desk: { waiting: desk.length, pastTarget: desk.filter((i) => i.pastTarget).length }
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
