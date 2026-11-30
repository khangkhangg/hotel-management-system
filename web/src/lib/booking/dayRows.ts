import type { Room, Stay } from './types.ts';

export type DayRow = { stay: Stay; room: string; kind: 'arriving' | 'inHouse' | 'leaving' | 'left' };

const live = (s: Stay) => s.status !== 'cancelled' && s.status !== 'no_show';

const kind = (s: Stay, day: string): DayRow['kind'] =>
	s.status === 'checked_out' ? 'left' : s.status === 'checked_in' ? (s.to === day ? 'leaving' : 'inHouse') : s.from === day ? 'arriving' : s.to === day ? 'leaving' : 'inHouse';

/** One row per stay that touches the day, in room order. Bookings without a room stay in the tray. */
export function dayRows(rooms: Room[], stays: Stay[], day: string): DayRow[] {
	const number = new Map(rooms.map((r) => [r.id, r.number]));
	return stays
		.filter((s) => live(s) && s.roomId && number.has(s.roomId) && s.from <= day && day <= s.to)
		.map((stay) => ({ stay, room: number.get(stay.roomId!)!, kind: kind(stay, day) }))
		.sort((a, b) => a.room.localeCompare(b.room, 'en', { numeric: true }));
}

/** Rooms nobody sleeps in that night. */
export function freeRooms(rooms: Room[], stays: Stay[], day: string): string[] {
	const busy = new Set(stays.filter((s) => live(s) && s.from <= day && day < s.to).map((s) => s.roomId));
	return rooms.filter((r) => !busy.has(r.id)).map((r) => r.number).sort((a, b) => a.localeCompare(b, 'en', { numeric: true }));
}
