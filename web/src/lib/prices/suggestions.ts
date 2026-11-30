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

const trim = (n: number) => String(Math.round(n * 100) / 100);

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
	return r ? (r.note ? `${r.value} (${r.note})` : r.value) : '';
}
