import type { Room, Stay } from './types.ts';

export type Night = { date: string; booked: number; total: number; percent: number };

/** For each night, how many rooms are held. More stays than rooms is an overbooking: booked shows it, percent stops at 100. A stay sleeps in every night from its arrival up to, not including, its departure. */
export function nightlyOccupancy(stays: Stay[], rooms: number, nights: string[]): Night[] {
	const held = stays.filter((s) => s.status !== 'cancelled' && s.status !== 'no_show');
	return nights.map((date) => {
		const booked = held.filter((s) => s.from <= date && date < s.to).length;
		return { date, booked, total: rooms, percent: rooms ? Math.min(100, Math.round((booked * 100) / rooms)) : 0 };
	});
}

/** Room nights booked over room nights on sale, as a whole percent. */
export function averageOccupancy(nights: Night[]): number {
	const total = nights.reduce((a, n) => a + n.total, 0);
	return total ? Math.round((nights.reduce((a, n) => a + Math.min(n.booked, n.total), 0) * 100) / total) : 0;
}

/** Occupancy of one room type: its own stays over its own rooms. */
export function occupancyFor(stays: Stay[], rooms: Room[], roomTypeId: string, nights: string[]): Night[] {
	return nightlyOccupancy(
		stays.filter((s) => s.roomTypeId === roomTypeId),
		rooms.filter((r) => r.roomTypeId === roomTypeId).length,
		nights
	);
}

