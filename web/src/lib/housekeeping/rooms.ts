import { dateFormat } from '#lib/format.ts';
import type { Room } from '#lib/booking/types.ts';

// Which rooms the Rooms screen lists under To clean and which under Other rooms. A room that is already on today's
// task list is shown there only; a finished task no longer hides its room.
/** `listOnce` is for a read only list that already shows the finished task: its clean room is not listed again under Other rooms. */
export function splitRooms(rooms: Room[], tasks: { roomId: string; status: string }[], listOnce = false): { toClean: Room[]; others: Room[] } {
	const onList = new Set(tasks.filter((t) => t.status !== 'done').map((t) => t.roomId));
	const finished = new Set(listOnce ? tasks.filter((t) => t.status === 'done').map((t) => t.roomId) : []);
	const order = (a: Room, b: Room) => a.floor - b.floor || a.number.localeCompare(b.number, undefined, { numeric: true });
	const needs = (r: Room) => (r.status === 'dirty' || r.status === 'inspect') && !onList.has(r.id);
	return { toClean: rooms.filter(needs).sort(order), others: rooms.filter((r) => !needs(r) && !onList.has(r.id) && !finished.has(r.id)).sort(order) };
}

export const allDone = (mine: { status: string }[]) => mine.length > 0 && mine.every((t) => t.status === 'done');

/** The hotel's own clock time, such as 11:19, for a moment stored in UTC. */
export const hotelClock = (iso: string, timeZone: string) =>
	dateFormat({ hour: '2-digit', minute: '2-digit', hourCycle: 'h23', timeZone }).format(new Date(iso));
