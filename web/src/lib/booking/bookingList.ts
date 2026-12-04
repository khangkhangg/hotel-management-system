export const PAGE = 25;

// A chip is the one status the API is asked for; All asks for none.
export const statusChips = ['all', 'confirmed', 'checked_in', 'checked_out', 'cancelled'] as const;
export type StatusChip = (typeof statusChips)[number];

export function bookingsPath(o: { q: string; status: StatusChip; from: string; to: string; offset: number }): string {
	const p = new URLSearchParams({ limit: String(PAGE), offset: String(o.offset) });
	if (o.q) p.set('q', o.q);
	if (o.status !== 'all') p.set('status', o.status);
	if (o.from) p.set('from', o.from);
	if (o.to) p.set('to', o.to);
	return `/api/reservations?${p}`;
}
