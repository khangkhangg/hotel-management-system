import { locale } from '#lib/i18n.ts';
// Revenue by source: the shape the API sends and the small calculations the Revenue sources and Channels screens share.
import { addDays } from './booking/dates.ts';

export type Point = { period: string; revenue: number; share: number };
export type Source = {
	key: string;
	label: string;
	kind: 'own' | 'booking_site' | 'seller';
	revenue: number;
	share: number;
	nights: number;
	keep: number;
	keepPerNight: number;
	cancelRate: number;
	compare?: { revenue: number; share: number; nights: number };
	series: Point[];
};
export type Campaign = { label: string; source: string; revenue: number; nights: number; bookings: number };
export type Report = {
	from: string;
	to: string;
	by: 'month' | 'week';
	compare: { from: string; to: string } | null;
	total: { revenue: number; nights: number; keep: number };
	groups: { own: number; bookingSites: number; sellers: number };
	periods: string[];
	sources: Source[];
	campaigns: Campaign[];
};

export type PeriodId = 'day' | 'week' | 'month' | 'quarter' | 'year';
export type CompareId = 'off' | 'previous' | 'last_year';

/** Millions with the unit, the way the boards write money here: 2,651m, 822m, 1.77m. */
export function millions(v: number): string {
	const m = v / 1_000_000;
	if (m === 0) return '0m';
	const digits = Math.abs(m) >= 10 ? 0 : 2;
	return `${m.toLocaleString(locale, { minimumFractionDigits: digits, maximumFractionDigits: digits })}m`;
}

/** "Sep" for a month key, "2 Nov" for a week that starts on that Monday. */
export function periodLabel(key: string): string {
	const d = new Date(key.length === 7 ? `${key}-01T00:00:00Z` : `${key}T00:00:00Z`);
	return d.toLocaleDateString(locale, key.length === 7 ? { month: 'short', timeZone: 'UTC' } : { day: 'numeric', month: 'short', timeZone: 'UTC' });
}

/** A share in basis points as a whole percent. */
export const pct = (bp: number): string => `${Math.round(bp / 100)}%`;

/** The change in points between the first and last month of a source's share. */
export function changePts(s: Source): number {
	if (s.series.length < 2) return 0;
	return Math.round((s.series[s.series.length - 1].share - s.series[0].share) / 100);
}

export const signed = (n: number): string => (n > 0 ? `+${n}` : n < 0 ? `−${-n}` : '0');

const iso = (d: Date) => d.toISOString().slice(0, 10);

/** Before a period is picked, the last three whole months: the first of the month two months back, to today. */
export function defaultRange(today: string): { from: string; to: string } {
	const d = new Date(`${today}T00:00:00Z`);
	return { from: iso(new Date(Date.UTC(d.getUTCFullYear(), d.getUTCMonth() - 2, 1))), to: today };
}

/** A period ending today: the day, the week from Monday, the month, quarter or year so far. */
export function rangeFor(id: PeriodId, today: string): { from: string; to: string } {
	const d = new Date(`${today}T00:00:00Z`);
	const y = d.getUTCFullYear(), m = d.getUTCMonth();
	if (id === 'day') return { from: today, to: today };
	if (id === 'week') return { from: addDays(today, -((d.getUTCDay() + 6) % 7)), to: today };
	if (id === 'month') return { from: iso(new Date(Date.UTC(y, m, 1))), to: today };
	if (id === 'quarter') return { from: iso(new Date(Date.UTC(y, m - (m % 3), 1))), to: today };
	return { from: iso(new Date(Date.UTC(y, 0, 1))), to: today };
}

/** Months for a long period, weeks for a short one, so the chart keeps a useful number of points. */
export const stepFor = (from: string, to: string): 'month' | 'week' => (Date.parse(to) - Date.parse(from) > 35 * 86_400_000 ? 'month' : 'week');

/** The facts the one-line summary needs: who keeps most a night, how far the own website moved, and against which site. */
export function focus(rep: Report): { best: Source; own: Source; ownPts: number; vsSite: Source; gap: number } | null {
	const own = rep.sources.find((s) => s.label === 'Own website');
	const site = rep.sources.find((s) => s.kind === 'booking_site');
	if (!own || !site || rep.sources.length < 2) return null;
	const best = rep.sources.reduce((a, b) => (b.keepPerNight > a.keepPerNight ? b : a));
	return { best, own, ownPts: changePts(own), vsSite: site, gap: own.keepPerNight - site.keepPerNight };
}
