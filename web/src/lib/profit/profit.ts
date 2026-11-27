import { addDays } from '#lib/booking/dates.ts';

export type Kind = 'day' | 'week' | 'month' | 'quarter' | 'year';
export type Range = { from: string; to: string };

/** The period so far: from its first day to today, both included. A week starts on Monday. */
export function periodRange(kind: Kind, today: string): Range {
	const [y, m] = today.split('-').map(Number);
	const pad = (n: number) => String(n).padStart(2, '0');
	if (kind === 'day') return { from: today, to: today };
	if (kind === 'week') {
		const dow = new Date(`${today}T00:00:00Z`).getUTCDay();
		return { from: addDays(today, -((dow + 6) % 7)), to: today };
	}
	const startMonth = kind === 'month' ? m : kind === 'quarter' ? m - ((m - 1) % 3) : 1;
	return { from: `${y}-${pad(startMonth)}-01`, to: today };
}

export function sameDaysLastYear(r: Range): Range {
	const back = (d: string) => `${Number(d.slice(0, 4)) - 1}${d.slice(4)}`;
	return { from: back(r.from), to: back(r.to) };
}

/** What changed against last year; null without a last-year figure, pct null when last year was zero. */
export function changeOf(now: number, last: number | undefined): { diff: number; pct: number | null } | null {
	if (last === undefined) return null;
	return { diff: now - last, pct: last === 0 ? null : Math.round(((now - last) / Math.abs(last)) * 1000) / 1000 };
}

/** How full the bar is: the staff share of revenue on a track that ends at `trackBp`. */
export const barShare = (staffBp: number, trackBp: number) => Math.min(1, Math.max(0, staffBp / trackBp));
