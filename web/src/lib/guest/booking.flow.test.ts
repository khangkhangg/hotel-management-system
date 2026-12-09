import { beforeEach, expect, test, vi } from 'vitest';
import { ApiError } from '#lib/api.ts';
import { createBooking } from './booking.svelte.ts';
import type { Info } from './types.ts';

const post = vi.hoisted(() => vi.fn());
const goto = vi.hoisted(() => vi.fn());
vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1') } }));
vi.mock('$app/navigation', () => ({ goto }));
vi.mock('#lib/booking/attribution.ts', () => ({ captureAttribution: () => ({}) }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get: vi.fn(), post } }));

const plan = { roomTypeId: 't', freeCancelUntilDays: 2, lateCancelPenalty: 'first_night', lateCancelPercent: 0 };
const info = {
	name: 'H',
	currency: 'USD',
	defaultLocale: 'en',
	today: '2026-12-01',
	payments: ['bank_transfer', 'hotel'],
	site: { texts: {}, policyAck: true },
	roomTypes: [{ id: 't', name: 'Deluxe' }],
	ratePlans: [{ ...plan, id: 'p', name: 'Flexible' }]
} as unknown as Info;
const quote = (soldOut = false) => ({ total: soldOut ? 0 : 12000, currency: 'USD', soldOut, free: soldOut ? 0 : 5, rooms: 6, lines: [] });

beforeEach(() => {
	post.mockReset();
	goto.mockReset();
});

const make = (i: Info = info) => {
	const b = createBooking(() => i, 'a1', { preview: false });
	[b.from, b.to] = ['2026-12-02', '2026-12-03'];
	return b;
};

test('with more than one way to pay nothing is preselected, and Confirm says why it waits', () => {
	post.mockResolvedValue({ plans: { p: quote() } });
	const b = make();
	b.start();
	expect(b.kind).toBe('');
	[b.name, b.email, b.policiesRead] = ['Ana', 'ana@example.com', true];
	b.chosen = { typeId: 't', planId: 'p' };
	b.quotes = { p: quote() };
	expect(b.missing).toBe('Choose how to pay');
	b.kind = 'hotel';
	expect(b.missing).toBe('');
});

test('the bar counts what else is still missing', () => {
	const b = make();
	b.start();
	b.chosen = { typeId: 't', planId: 'p' };
	b.quotes = { p: quote() };
	// no name, no email, no policies ticked, no way to pay
	expect(b.missing).toBe('Enter your name');
	expect(b.missingMore).toBe(3);
	b.name = 'Ana';
	expect(b.missingMore).toBe(2);
});

test('with only one way to pay it is chosen for the guest', () => {
	post.mockResolvedValue({ plans: { p: quote() } });
	const b = make({ ...info, payments: ['hotel'] });
	b.start();
	expect(b.kind).toBe('hotel');
});

test('the policies tick blocks Confirm when the hotel has policy text, and is not asked when it has none', () => {
	const policy = { ...info, site: { texts: {}, policyAck: true } } as unknown as Info;
	const none = { ...info, site: { texts: {}, policyAck: false } } as unknown as Info;
	for (const [i, asked] of [[policy, true], [none, false]] as const) {
		const b = make(i);
		[b.name, b.email, b.kind] = ['Ana', 'ana@example.com', 'hotel'];
		b.chosen = { typeId: 't', planId: 'p' };
		b.quotes = { p: quote() };
		expect(b.missing !== '').toBe(asked);
		b.policiesRead = true;
		expect(b.missing).toBe('');
	}
});

test('rooms cannot exceed adults: more rooms raise the adults, fewer adults lower the rooms', () => {
	const b = make();
	b.adults = '2';
	b.rooms = '3';
	expect(b.adults).toBe('3');
	b.adults = '1';
	expect(b.rooms).toBe('1');
});

test('a bad promo code keeps the room list, names the problem beside the field, and can be removed', async () => {
	let calls = 0;
	post.mockImplementation(async (path: string, body: { promo?: string }) => {
		calls++;
		if (!path.endsWith('/availability')) return quote();
		if (body.promo) throw new ApiError(400, 'promo_invalid', 'nope');
		return { plans: { p: quote() } };
	});
	const b = make();
	b.promo = 'NOPE';
	await b.search();
	expect(b.cards).toHaveLength(1);
	expect(b.promoError).toBe(true);
	expect(b.error).toBe('');
	expect(b.promo).toBe('NOPE');
	await b.removePromo();
	expect(b.promo).toBe('');
	expect(b.promoError).toBe(false);
	expect(b.cards).toHaveLength(1);
	expect(calls).toBeGreaterThan(2);
});

test('the next free dates are the first dates after these with a room, and say so when there are none', async () => {
	const free = ['2026-12-05'];
	post.mockImplementation(async (_path: string, body: { rooms: { from: string }[] }) => ({ plans: { p: quote(!free.includes(body.rooms[0].from)) } }));
	const b = make();
	await b.search();
	expect(b.allSoldOut).toBe(true);
	await b.nextDates();
	expect([b.from, b.to]).toEqual(['2026-12-05', '2026-12-06']);
	expect(b.allSoldOut).toBe(false);

	free.length = 0;
	const c = make();
	await c.search();
	await c.nextDates();
	expect([c.from, c.to]).toEqual(['2026-12-02', '2026-12-03']);
	expect(c.noNextDates).toBe(true);
});

test('a booking that is made goes to its own address, so a refresh or Back finds it', async () => {
	post.mockImplementation(async (path: string) => (path.endsWith('/bookings') ? { code: 'ABC123', total: 12000, currency: 'USD', status: 'confirmed' } : { plans: { p: quote() } }));
	const b = make();
	await b.search();
	await b.select('t', 'p');
	[b.name, b.email, b.kind, b.policiesRead] = ['Ana', 'ana@example.com', 'hotel', true];
	await b.book();
	expect(goto).toHaveBeenCalledWith('/book/a1/booking/ABC123', { reset: false });
});

test('special requests and arrival time travel with the booking', async () => {
	post.mockImplementation(async (path: string) => (path.endsWith('/bookings') ? { code: 'ABC123', total: 1, currency: 'USD', status: 'confirmed' } : { plans: { p: quote() } }));
	const b = make();
	await b.search();
	await b.select('t', 'p');
	[b.name, b.email, b.kind, b.policiesRead, b.requests, b.arrival] = ['Ana', 'ana@example.com', 'hotel', true, 'High floor please', '15:30'];
	await b.book();
	const sent = post.mock.calls.find((c) => c[0] === '/api/public/a1/bookings')?.[1] as { guest: { requests?: string; arrivalTime?: string } };
	expect(sent.guest).toMatchObject({ requests: 'High floor please', arrivalTime: '15:30' });
});

test('a fast double tap on Confirm sends the booking once', async () => {
	post.mockImplementation(async (path: string) => (path.endsWith('/bookings') ? { code: 'ABC123', total: 1, currency: 'USD', status: 'confirmed' } : { plans: { p: quote() } }));
	const b = make();
	await b.search();
	await b.select('t', 'p');
	[b.name, b.email, b.kind, b.policiesRead] = ['Ana', 'ana@example.com', 'hotel', true];
	await Promise.all([b.book(), b.book()]);
	expect(post.mock.calls.filter(([path]) => String(path).endsWith('/bookings'))).toHaveLength(1);
});
