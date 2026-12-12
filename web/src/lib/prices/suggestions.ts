import { engineText } from './engineText.ts';
import { numberFormat } from '#lib/format.ts';
import { plainMoney, signedMoney } from './grid.ts';

export type Reason = { label: string; value: string; note: string };
export type Sug = {
	id: string;
	kind: string;
	title: string;
	target: string;
	change: Record<string, unknown>;
	reason: Reason[];
	expectedEffect: number;
	risk: 'safe' | 'check';
	confidence: 'high' | 'medium' | 'low';
	state: string;
};

const trim = (n: number) => numberFormat({ maximumFractionDigits: 2 }).format(n);

/** 1.85m and 110k for dong and rupiah, as the boards write them; other currencies keep their full amount. */
export function shortMoney(amount: number, currency: string): string {
	if (currency !== 'VND' && currency !== 'IDR') return plainMoney(amount, currency);
	const a = Math.abs(amount);
	const sign = amount < 0 ? '-' : '';
	return sign + (a >= 5e4 ? `${trim(a / 1e6)}m` : a >= 1000 ? `${Math.round(a / 1000)}k` : String(a));
}

export const signedShort = (amount: number, currency: string): string =>
	currency !== 'VND' && currency !== 'IDR' ? signedMoney(amount, currency) : (amount < 0 ? '' : '+') + shortMoney(amount, currency);

export const split = (list: Sug[]) => ({ safe: list.filter((s) => s.risk === 'safe'), check: list.filter((s) => s.risk !== 'safe') });

export const sumEffect = (list: Sug[]): number => list.reduce((sum, s) => sum + s.expectedEffect, 0);

export const match = (list: Sug[], q: string): Sug[] => {
	const needle = q.trim().toLowerCase();
	return needle ? list.filter((s) => s.title.toLowerCase().includes(needle)) : list;
};

/** The old and new price of a change, or nulls when the change is not a pair of amounts. */
export function fromTo(change: Record<string, unknown>): { from: number | null; to: number | null } {
	const num = (v: unknown) => (typeof v === 'number' ? v : null);
	return { from: num(change.from), to: num(change.to) };
}

export function reasonLine(s: Sug): string {
	const r = s.reason[0];
	return r ? (r.note ? `${engineText(r.value)} (${engineText(r.note)})` : engineText(r.value)) : '';
}


/** The room type and plan a suggestion is about: its title without the night. */
const roomOf = (s: Sug) => s.title.replace(/, [^,]*$/, '');

/** The room types and plans that have suggestions, most first, and the list narrowed to one of them. */
export function byRoom(list: Sug[], pick = ''): { id: string; n: number }[] & { list: Sug[] } {
	const counts = new Map<string, number>();
	for (const s of list) counts.set(roomOf(s), (counts.get(roomOf(s)) ?? 0) + 1);
	const groups = [...counts].map(([id, n]) => ({ id, n })).sort((a, b) => b.n - a.n);
	return Object.assign(groups, { list: pick ? list.filter((s) => roomOf(s) === pick) : list });
}
