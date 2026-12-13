import { describe, expect, it, test } from 'vitest';
import { byRoom, fromTo, match, reasonLine, shortMoney, signedShort, split, sumEffect, type Sug } from './suggestions.ts';

const s = (o: Partial<Sug>): Sug => ({ id: 'x', kind: 'price', title: 'Deluxe, Fri 4 Dec', target: '', change: {}, reason: [], expectedEffect: 0, risk: 'safe', confidence: 'high', state: 'open', ...o });

describe('shortMoney', () => {
	it('writes millions and thousands for dong', () => {
		expect(shortMoney(1850000, 'VND')).toBe('₫1.85M');
		expect(shortMoney(2000000, 'VND')).toBe('₫2M');
		expect(shortMoney(30000, 'VND')).toBe('₫30K');
		expect(shortMoney(110000, 'VND')).toBe('₫110K');
		expect(shortMoney(-110000, 'VND')).toBe('-₫110K');
		expect(shortMoney(46000000, 'VND')).toBe('₫46M');
	});
	it('keeps the full amount for other currencies', () => {
		expect(shortMoney(12000, 'USD')).toBe('$120');
	});
	it('signs the change', () => {
		expect(signedShort(600000, 'VND')).toBe('+₫600K');
		expect(signedShort(-110000, 'VND')).toBe('-₫110K');
	});
});

describe('lists', () => {
	it('splits safe from needs a person and sums effects', () => {
		const list = [s({ id: 'a', expectedEffect: 5 }), s({ id: 'b', risk: 'check', expectedEffect: 7 }), s({ id: 'c', expectedEffect: 1 })];
		const { safe, check } = split(list);
		expect(safe.map((x) => x.id)).toEqual(['a', 'c']);
		expect(check.map((x) => x.id)).toEqual(['b']);
		expect(sumEffect(safe)).toBe(6);
	});
	it('finds a night or room type, ignoring case', () => {
		const list = [s({ title: 'Deluxe, Fri 4 Dec' }), s({ title: 'Suite, Sat 12 Dec' })];
		expect(match(list, 'suite').length).toBe(1);
		expect(match(list, '  ').length).toBe(2);
	});
	it('reads from and to out of a change, and says when there are none', () => {
		expect(fromTo({ from: 1, to: 2 })).toEqual({ from: 1, to: 2 });
		expect(fromTo({ from: '$100', to: '$120' })).toEqual({ from: null, to: null });
	});
	it('writes the first reason on one line', () => {
		expect(reasonLine(s({ reason: [{ label: 'Recent bookings', value: '14 in the last 7 days', note: 'usually 9' }] }))).toBe('14 in the last 7 days (usually 9)');
		expect(reasonLine(s({}))).toBe('');
	});
});

describe('byRoom', () => {
	it('counts the suggestions of each room type and plan, most first, and filters by one', () => {
		const a = s({ id: 'a', title: 'Deluxe (Flexible), Fri 4 Dec' }), b = s({ id: 'b', title: 'Deluxe (Flexible), Sat 5 Dec' }), c = s({ id: 'c', title: 'Suite (Flexible), Fri 4 Dec' });
		expect(byRoom([c, a, b]).map((g) => [g.id, g.n])).toEqual([['Deluxe (Flexible)', 2], ['Suite (Flexible)', 1]]);
		expect(byRoom([c, a, b], 'Suite (Flexible)').list).toEqual([c]);
		expect(byRoom([c, a, b], '').list).toHaveLength(3);
	});
});

test('short money uses the decimal mark of the chosen language', async () => {
	const { loadLocale, setLocale } = await import('../i18n.ts');
	await loadLocale('vi');
	setLocale('vi');
	try {
		expect(shortMoney(1850000, 'VND')).toMatch(/^1,85\sTr/);
	} finally {
		setLocale('en');
	}
});
