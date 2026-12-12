import { numberFormat } from '#lib/format.ts';
import { formatMoney } from '#lib/booking/money.ts';

export type Period = 'day' | 'week' | 'month' | 'quarter' | 'year';
export type Compare = 'none' | 'previous' | 'last_year';

export type Numbers = { revenue: number; rooms: number; extras: number; sold: number; available: number; occupancy: number; adr: number; revpar: number };
export type Summary = { currency: string; period: Period; from: string; to: string; compareFrom?: string; compareTo?: string; now: Numbers; before?: Numbers };
export type Point = Numbers & { from: string; days: number };
export type Trend = { currency: string; step: 'month' | 'week' | 'day'; points: Point[]; lastYear?: Point[]; expected?: number };
export type Month = { month: string; forecast: number; low: number; high: number; target: number; lastYear: number; booked: number; bookedPct: number; pace: number; occupancy: number; holiday?: string };
export type Holiday = { name: string; from: string; to: string };
export type Change = { title: string; kind: string; effect: number; href: string };
export type Outlook = { currency: string; enough: boolean; months: Month[]; accuracy: { within: number; of: number; error: number }; holidays: Holiday[]; changes: Change[] };

const places = (currency: string) => (['VND', 'JPY', 'KRW', 'CLP', 'IDR'].includes(currency) ? 0 : 2);
const grouped = numberFormat({ maximumFractionDigits: 0 });

/** An amount in millions of the currency: 861m, 1.67m, 1,060m. Under a million it is written in full. */
export function compact(minor: number, currency: string): string {
	const major = minor / 10 ** places(currency);
	const m = major / 1_000_000;
	if (Math.abs(m) < 1) return currency === 'VND' ? grouped.format(major) : formatMoney(minor, currency);
	return `${Math.abs(m) >= 10 ? grouped.format(m) : numberFormat({ maximumFractionDigits: 2 }).format(m)}m`;
}

export function signedCompact(minor: number, currency: string): string {
	return minor > 0 ? `+${compact(minor, currency)}` : minor < 0 ? `-${compact(-minor, currency)}` : '0';
}

/** How much a number moved, in percent, or null when there is nothing to compare with. */
export function pctChange(now: number, before: number): number | null {
	return before > 0 ? Math.round(((now - before) * 100) / before) : null;
}

/** The holiday list sends English names; a language that has its own word for one (forecast.holidayName.<name>) uses it. */
export const holidayName = (name: string, t: (key: string) => string): string => {
	const key = `forecast.holidayName.${name.toLowerCase().replace(/\W+/g, '_')}`;
	const word = t(key);
	return word === key ? name : word;
};

export const pct1 = (v: number) => `${numberFormat({ maximumFractionDigits: 1, minimumFractionDigits: 1 }).format(v)}%`;
/** A figure with at most one decimal, with the staff language's decimal mark. */
export const num = (v: number) => numberFormat({ maximumFractionDigits: 1 }).format(v);
export const signedPct = (v: number) => `${v > 0 ? '+' : v < 0 ? '-' : ''}${Math.abs(v)}%`;

/** The step of the trend chart follows the period (decision 5 of the board). */
export function stepFor(period: Period): { step: Trend['step']; period: Period } {
	if (period === 'day') return { step: 'day', period: 'month' };
	if (period === 'week') return { step: 'week', period: 'week' };
	return { step: 'month', period };
}

export function tracked(months: { month: string; pace: number }[]) {
	return { ahead: months.filter((m) => m.pace >= 0).map((m) => m.month), behind: months.filter((m) => m.pace < 0).map((m) => m.month) };
}
