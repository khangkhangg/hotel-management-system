import type { Block, Room, Stay } from './types.ts';

export type DayRow = { stay: Stay; room: string; kind: 'arriving' | 'notArrived' | 'inHouse' | 'leaving' | 'left' };

const live = (s: Stay) => s.status !== 'cancelled' && s.status !== 'no_show';

const kind = (s: Stay, day: string, today: string): DayRow['kind'] =>
	s.status === 'checked_out' ? 'left' : s.status === 'checked_in' ? (s.to === day ? 'leaving' : 'inHouse') : s.from === day ? 'arriving' : s.to === day ? 'leaving' : day <= today ? 'notArrived' : 'inHouse';

/** One row per stay that touches the day, in room order. Bookings without a room stay in the tray. */
export function dayRows(rooms: Room[], stays: Stay[], day: string, today: string): DayRow[] {
	const number = new Map(rooms.map((r) => [r.id, r.number]));
	return stays
		.filter((s) => live(s) && s.roomId && number.has(s.roomId) && s.from <= day && day <= s.to)
		.map((stay) => ({ stay, room: number.get(stay.roomId!)!, kind: kind(stay, day, today) }))
		.sort((a, b) => a.room.localeCompare(b.room, 'en', { numeric: true }));
}

/** Rooms nobody sleeps in that night. */
export function freeRooms(rooms: Room[], stays: Stay[], day: string, blocks: Block[] = []): string[] {
	const busy = new Set(stays.filter((s) => live(s) && s.from <= day && day < s.to).map((s) => s.roomId));
	const shut = new Set(blocks.filter((b) => b.from <= day && day < b.to).map((b) => b.roomId));
	return rooms.filter((r) => r.status !== 'out_of_order' && !shut.has(r.id) && !busy.has(r.id)).map((r) => r.number).sort((a, b) => a.localeCompare(b, 'en', { numeric: true }));
}

/** Rooms taken out of sale for that night. */
export function blockedRooms(rooms: Room[], blocks: Block[], day: string): string[] {
	const shut = new Set(blocks.filter((b) => b.from <= day && day < b.to).map((b) => b.roomId));
	return rooms.filter((r) => shut.has(r.id)).map((r) => r.number).sort((a, b) => a.localeCompare(b, 'en', { numeric: true }));
}

/** "107, 108, 109, 110" becomes "107-110". Only runs of three or more fold. */
export function roomRanges(numbers: string[]): string {
	const out: string[] = [];
	for (let i = 0; i < numbers.length; ) {
		let j = i;
		while (j + 1 < numbers.length && Number(numbers[j + 1]) === Number(numbers[j]) + 1) j++;
		out.push(j - i >= 2 ? `${numbers[i]}-${numbers[j]}` : numbers.slice(i, j + 1).join(', '));
		i = j + 1;
	}
	return out.join(', ');
}
