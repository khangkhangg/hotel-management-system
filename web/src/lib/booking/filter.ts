import type { Block, Room, Stay } from './types.ts';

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
export function freePerNight(stays: Stay[], rooms: Room[], nights: string[], blocks: Block[] = []): number[] {
	const sellable = rooms.filter((r) => r.status !== 'out_of_order').length;
	const held = stays.filter((s) => s.status !== 'cancelled' && s.status !== 'no_show');
	return nights.map((d) => Math.max(0, sellable - blocks.filter((b) => b.from <= d && d < b.to).length - held.filter((s) => s.from <= d && d < s.to).length));
}

/** Ruling: a move to a room of another type can change the rate, so it asks first. Same type moves keep the toast and Undo. */
export function changesRoomType(rooms: Room[], s: Stay, roomId: string): boolean {
	const to = rooms.find((r) => r.id === roomId);
	return !!to && to.roomTypeId !== s.roomTypeId;
}
