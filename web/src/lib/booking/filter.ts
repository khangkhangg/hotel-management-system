import type { Room, Stay } from './types.ts';

export type StayFilter = { search?: string; roomTypeId?: string; source?: string; status?: string };

export function filterStays(stays: Stay[], f: StayFilter): Stay[] {
	const q = (f.search ?? '').trim().toLocaleLowerCase();
	return stays.filter(
		(s) =>
			(!q || s.guestName.toLocaleLowerCase().includes(q) || s.code.toLocaleLowerCase().includes(q)) &&
			(!f.roomTypeId || s.roomTypeId === f.roomTypeId) &&
			(!f.source || s.source === f.source) &&
			(!f.status || s.status === f.status)
	);
}

/** Free rooms per night: rooms that can be sold, less the stays that sleep there (a stay does not sleep on its departure day). */
export function freePerNight(stays: Stay[], rooms: Room[], nights: string[]): number[] {
	const sellable = rooms.filter((r) => r.status !== 'out_of_order').length;
	const held = stays.filter((s) => s.status !== 'cancelled' && s.status !== 'no_show');
	return nights.map((d) => Math.max(0, sellable - held.filter((s) => s.from <= d && d < s.to).length));
}
