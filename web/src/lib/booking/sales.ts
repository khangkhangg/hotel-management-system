import { overlapColumns } from './dates.ts';
import type { Hold, Room, StopSell } from './types.ts';

export type SalesRow = { key: string; kind: 'hold' | 'stop'; name: string; unlinked: number; start: number; span: number };

/** Bars for rooms the desk cannot sell: held group rooms and closed room types, placed on the shown days. */
export function salesRows(days: string[], rooms: Room[], stops: StopSell[], holds: Hold[]): SalesRow[] {
	const out: SalesRow[] = [];
	for (const h of holds) {
		const p = overlapColumns(days, h.from, h.to);
		if (p) out.push({ key: `hold-${h.id}`, kind: 'hold', name: h.name, unlinked: h.unlinked, start: p.start, span: p.span });
	}
	for (const s of stops) {
		const p = overlapColumns(days, s.from, s.to);
		if (p) out.push({ key: `stop-${s.roomTypeId}-${s.from}`, kind: 'stop', name: rooms.find((r) => r.roomTypeId === s.roomTypeId)?.roomTypeName ?? '', unlinked: 0, start: p.start, span: p.span });
	}
	return out;
}
