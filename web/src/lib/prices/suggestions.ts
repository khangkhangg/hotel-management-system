import { engineText } from './engineText.ts';
import { numberFormat } from '#lib/format.ts';
import { roundMoney } from '../booking/money.ts';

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

export const shortMoney = (amount: number, currency: string): string => roundMoney(amount, currency).replace(/\.00$/, '');
export const signedShort = (amount: number, currency: string): string => (amount < 0 ? '' : '+') + shortMoney(amount, currency);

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
