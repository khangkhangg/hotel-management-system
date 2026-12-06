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

/** Free rooms per night: rooms that can be sold, less the stays that sleep there (a stay does not sleep on its departure day). Counted per room type, so an oversold type does not hide the free rooms of another. */
export function freePerNight(stays: Stay[], rooms: Room[], nights: string[], blocks: Block[] = []): number[] {
	const sellable = rooms.filter((r) => r.status !== 'out_of_order');
	const typeOf = new Map(rooms.map((r) => [r.id, r.roomTypeId]));
	const held = stays.filter((s) => s.status !== 'cancelled' && s.status !== 'no_show');
	return nights.map((d) => {
		const taken = new Map<string, number>();
		for (const s of held) if (s.from <= d && d < s.to) taken.set(s.roomTypeId, (taken.get(s.roomTypeId) ?? 0) + 1);
		for (const b of blocks) if (b.from <= d && d < b.to) taken.set(typeOf.get(b.roomId) ?? '', (taken.get(typeOf.get(b.roomId) ?? '') ?? 0) + 1);
		const total = new Map<string, number>();
		for (const r of sellable) total.set(r.roomTypeId, (total.get(r.roomTypeId) ?? 0) + 1);
		return [...total].reduce((n, [type, count]) => n + Math.max(0, count - (taken.get(type) ?? 0)), 0);
	});
}

/** Ruling: a move to a room of another type can change the rate, so it asks first. Same type moves keep the toast and Undo. */
export function changesRoomType(rooms: Room[], s: Stay, roomId: string): boolean {
	const to = rooms.find((r) => r.id === roomId);
	return !!to && to.roomTypeId !== s.roomTypeId;
}
