import type { CalendarData } from '#lib/booking/types.ts';
import type { Today } from './today.ts';

// What the manager and owner Today screens need to judge the day (docs/target-model.md 4.1).
export type Task = { id: string; roomId: string; roomNumber: string; status: string; roomStatus?: string; assignedTo: string | null };
export type Person = { id: string; name: string; role: string };
/** A shift the system closed at the planned end, waiting for a manager. */
export type ClockFix = { shiftId: string; name: string; startedAt: string; endedAt: string; suggestedEnd: string | null };
export type Ticket = { id: string; roomNumber: string; description: string; status: string; createdAt: string };

// Alerts the front desk handles. The manager's Decisions list leaves them out, because the guests show under Stuck today.
export const deskChores = ['unassigned_arrival', 'room_not_ready', 'unpaid_arrival', 'unpaid_departure', 'late_checkout', 'likely_no_show', 'returning_guest', 'reconfirm_missing', 'tag_not_answered'];

// Arrivals that cannot go to a room yet: no room given, or the room is not ready.
export function stuckToday(view: Today) {
	return view.needs.flatMap((n) => {
		const r = n.reasons.find((x) => x.kind === 'no_room' || x.kind === 'not_ready');
		return r ? [{ reservationId: n.reservationId, guest: n.guest, roomId: n.stay?.roomId ?? null, typeId: n.stay?.roomTypeId, room: r.kind === 'not_ready' ? r.room : null, state: r.kind === 'not_ready' ? r.state : '', kind: r.kind as 'no_room' | 'not_ready' }] : [];
	});
}

/** Clean rooms of the type that nobody holds tonight: the rooms an arrival stuck in a dirty one can really be moved to. */
export function freeCleanRooms(data: CalendarData, today: string, typeId: string | undefined): string[] {
	const held = new Set(data.stays.filter((s) => (s.status === 'confirmed' || s.status === 'checked_in') && s.from <= today && s.to > today).map((s) => s.roomId));
	return data.rooms.filter((r) => r.status === 'clean' && r.roomTypeId === typeId && !held.has(r.id)).map((r) => r.number);
}

// Who arrives and who leaves today, by name. Arrivals come first.
export function movements(data: CalendarData, today: string) {
	const rows = (direction: 'arriving' | 'leaving', keep: (s: CalendarData['stays'][number]) => boolean) =>
		data.stays
			.filter(keep)
			.sort((a, b) => a.guestName.localeCompare(b.guestName))
			.map((s) => ({ reservationId: s.reservationId, guest: s.guestName, room: data.rooms.find((r) => r.id === s.roomId)?.number ?? null, direction }));
	return [
		...rows('arriving', (s) => s.from === today && (s.status === 'confirmed' || s.status === 'pending')),
		...rows('leaving', (s) => s.to === today && s.status === 'checked_in')
	];
}

// Open cleaning rooms per clocked-in housekeeper, the ones held by someone not working now, and the rooms nobody holds.
export function shiftLoad(tasks: Task[], people: Person[], onShift: Set<string>) {
	const open = tasks.filter((t) => t.status !== 'done');
	const keepers = people.filter((p) => p.role === 'housekeeping').map((p) => ({ id: p.id, name: p.name, rooms: open.filter((t) => t.assignedTo === p.id).map((t) => t.roomNumber) }));
	return {
		crew: keepers.filter((p) => onShift.has(p.id)),
		away: keepers.filter((p) => !onShift.has(p.id) && p.rooms.length),
		unheld: open.filter((t) => !t.assignedTo).map((t) => t.roomNumber)
	};
}

export const doneBy = (tasks: Task[], id: string) => tasks.filter((x) => x.status === 'done' && x.assignedTo === id).length;

// The housekeeper with the fewest open rooms. A tie goes to the first name in the list.
export const leastBusy = <T extends { rooms: string[] }>(crew: T[]): T | undefined => crew.reduce<T | undefined>((best, p) => (!best || p.rooms.length < best.rooms.length ? p : best), undefined);

// What the Send to button does for a room: give its open cleaning task to the least busy housekeeper.
// With no room given, row number nth gets the nth unclean room nobody holds, so two guests do not get the same room.
export function sendOption(roomId: string | null, tasks: Task[], crew: { id: string; name: string; rooms: string[] }[], nth = 0, away: typeof crew = []) {
	const open = tasks.filter((t) => t.status !== 'done');
	const task = roomId ? open.find((t) => t.roomId === roomId) : open.filter((t) => !t.assignedTo && t.roomStatus !== 'clean').sort((a, b) => a.roomNumber.localeCompare(b.roomNumber))[nth];
	if (!task) return { kind: 'none' as const };
	if (task.assignedTo) return { kind: 'held' as const, by: [...crew, ...away].find((p) => p.id === task.assignedTo)?.name ?? '' };
	const to = leastBusy(crew);
	return to ? { kind: 'send' as const, task, to } : { kind: 'nobody' as const };
}

// Tickets still open, oldest first, with their age in minutes.
export const openIssues = (tickets: Ticket[], now: Date) =>
	tickets
		.filter((t) => t.status !== 'done')
		.map((t) => ({ ...t, minutes: Math.max(0, Math.floor((now.getTime() - new Date(t.createdAt).getTime()) / 60000)) }))
		.sort((a, b) => b.minutes - a.minutes);

/** Ruling: a suggestion is a cleaning task nobody holds, offered to whoever has the fewest rooms once the earlier suggestions count. One tap on Give applies it; nothing moves on its own. */
export function suggestedAssignments(tasks: Task[], people: Person[], onShift: Set<string>) {
	const { crew, unheld } = shiftLoad(tasks, people, onShift);
	return tasks
		.filter((t) => t.status !== 'done' && !t.assignedTo && unheld.includes(t.roomNumber))
		.flatMap((task) => {
			const to = leastBusy(crew);
			if (!to) return [];
			to.rooms.push(task.roomNumber);
			return [{ task, to }];
		});
}

// The plan before and after: each housekeeper's rooms now, and the rooms the suggestions would add.
export const planAfter = (crew: { id: string; name: string; rooms: string[] }[], suggestions: { task: { roomNumber: string }; to: { id: string } }[]) =>
	crew.map((p) => ({ ...p, adds: suggestions.filter((s) => s.to.id === p.id).map((s) => s.task.roomNumber) }));

/** The suggestions as one row per person, so six rooms for Mai read as one line with one button. */
export const suggestionsByPerson = (suggestions: ReturnType<typeof suggestedAssignments>) =>
	suggestions.reduce<{ to: { id: string; name: string }; tasks: Task[] }[]>((rows, s) => {
		const row = rows.find((r) => r.to.id === s.to.id);
		if (row) row.tasks.push(s.task);
		else rows.push({ to: s.to, tasks: [s.task] });
		return rows;
	}, []);
