import { addDays } from './dates.ts';

export type Span = { from: string; to: string };

/** Cells are nights: dragging from one cell to another books every night from the first to the last, whichever way it was dragged. */
export function cellsToSpan(days: string[], a: number, b: number): Span {
	const lo = Math.min(a, b);
	const hi = Math.max(a, b);
	return { from: days[lo], to: addDays(days[hi], 1) };
}

export const shift = (s: Span, by: number): Span => ({ from: addDays(s.from, by), to: addDays(s.to, by) });

/** Moves one edge. A stay always keeps at least one night. */
export function resizeEdge(s: Span, edge: 'start' | 'end', by: number): Span {
	if (edge === 'end') {
		const to = addDays(s.to, by);
		return { from: s.from, to: to > s.from ? to : addDays(s.from, 1) };
	}
	const from = addDays(s.from, by);
	return { from: from < s.to ? from : addDays(s.to, -1), to: s.to };
}
