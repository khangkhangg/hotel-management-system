import { expect, test } from 'vitest';
import { roomCards } from './cards.ts';
import { photoSet, photoSrc } from './photos.ts';
import type { Info, Quote } from './types.ts';

const quote = (more: Partial<Quote> = {}): Quote => ({ total: 12000, currency: 'USD', soldOut: false, free: 4, rooms: 5, lines: [], ...more });
const info = { roomTypes: [{ id: 't' }], ratePlans: [{ id: 'p', roomTypeId: 't' }, { id: 'q', roomTypeId: 't' }] } as unknown as Info;

test('left is null at 4 free and 3 at 3 free', () => {
	expect(roomCards(info, { p: quote({ free: 4 }) })[0].left).toBeNull();
	expect(roomCards(info, { p: quote({ free: 3 }) })[0].left).toBe(3);
	expect(roomCards(info, { p: quote({ free: 2 }) })[0].left).toBe(2);
});

test('a card shows the lowest total of its open rates, and is sold out when all are', () => {
	const [card] = roomCards(info, { p: quote({ total: 9000, soldOut: true }), q: quote({ total: 15000 }) });
	expect([card.from, card.soldOut, card.plans.length]).toEqual([15000, false, 2]);
	expect(roomCards(info, { p: quote({ soldOut: true, free: 0 }) })[0]).toMatchObject({ from: null, soldOut: true, left: null });
});

test('a room type with no priced plan has no card', () => {
	expect(roomCards(info, {})).toEqual([]);
});

test('photo addresses carry the wanted width', () => {
	expect(photoSrc('a1', 'x')).toBe('/api/public/a1/photos/x');
	expect(photoSet('a1', 'x')).toBe('/api/public/a1/photos/x?w=400 400w, /api/public/a1/photos/x?w=800 800w, /api/public/a1/photos/x?w=1600 1600w, /api/public/a1/photos/x?w=2400 2400w');
});
