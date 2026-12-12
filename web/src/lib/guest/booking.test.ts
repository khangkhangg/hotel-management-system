import { beforeEach, expect, test, vi } from 'vitest';
import { page } from '$app/state';
import { ApiError } from '#lib/api.ts';
import { createBooking } from './booking.svelte.ts';
import { keepStay } from './stay.ts';
import type { Info } from './types.ts';

const post = vi.hoisted(() => vi.fn());
const get = vi.hoisted(() => vi.fn());
const params = vi.hoisted(() => ({ slug: 'a1' }) as { slug: string; code?: string });
const capture = vi.hoisted(() => vi.fn(() => ({})));
vi.mock('$app/state', () => ({ page: { params, url: new URL('http://x/book/a1') } }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post } }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() })); // book() moves to the booking's own address
vi.mock('#lib/booking/attribution.ts', () => ({ captureAttribution: capture }));

const plan = { roomTypeId: 't', freeCancelUntilDays: 2, lateCancelPenalty: 'first_night', lateCancelPercent: 0 };
const info = {
	name: 'H', currency: 'USD', defaultLocale: 'en', today: '2026-12-01', payments: ['hotel'],
	roomTypes: [{ id: 't', name: 'Deluxe' }],
	ratePlans: [{ ...plan, id: 'p', name: 'Flexible' }, { ...plan, id: 'q', name: 'Saver' }]
} as unknown as Info;
const quote = { total: 12000, currency: 'USD', soldOut: false, free: 5, rooms: 6, lines: [] };
const paths = () => post.mock.calls.map((c) => c[0] as string);

beforeEach(() => {
	post.mockReset();
	capture.mockClear();
	post.mockResolvedValue({ plans: { p: quote, q: quote } });
});

const ready = () => {
	const b = createBooking(() => info, 'a1', { preview: false });
	[b.from, b.to] = ['2026-12-02', '2026-12-03'];
	return b;
};

test('search posts availability once and builds one card per room type', async () => {
	const b = ready();
	await b.search();
	expect(paths()).toEqual(['/api/public/a1/availability']);
	expect(b.cards.map((c) => [c.type.id, c.plans.length])).toEqual([['t', 2]]);
});

test('long stay monthly quotes replace the nightly plans of their type', async () => {
	post.mockResolvedValue({ plans: { p: quote, q: { ...quote, monthly: { stayCost: 12000 } } } });
	const b = ready();
	await b.search();
	expect(b.cards[0].plans.map((p) => p.plan.id)).toEqual(['q']);
});

test('plans the reply leaves out are quoted one by one', async () => {
	post.mockImplementation(async (path: string) => (path.endsWith('/availability') ? { plans: { p: null } } : quote));
	const b = ready();
	await b.search();
	expect(paths()).toEqual(['/api/public/a1/availability', '/api/public/a1/quote']);
	expect(post.mock.calls[1][1].rooms[0]).toMatchObject({ roomTypeId: 't', ratePlanId: 'q', from: '2026-12-02' });
	expect(Object.keys(b.quotes)).toEqual(['q']);
});

test('changing dates, guests or rooms after a search clears quotes and chosen', async () => {
	for (const change of [{ from: '2026-12-05' }, { to: '2026-12-09' }, { adults: '1' }, { children: '1' }, { rooms: '2' }]) {
		const b = ready();
		await b.search();
		await b.select('t', 'p');
		expect(b.current).toBeDefined();
		Object.assign(b, change);
		expect([b.quotes, b.chosen, b.searched]).toEqual([{}, null, false]);
	}
});

test('an answer that arrives after the dates changed is dropped', async () => {
	let answer = (_: unknown) => {};
	post.mockReturnValue(new Promise((r) => (answer = r)));
	const b = ready();
	const asked = b.search();
	b.to = '2026-12-09';
	answer({ plans: { p: quote } });
	await asked;
	expect([b.quotes, b.busy]).toEqual([{}, false]);
});

test('an offer price that arrives after the dates changed is dropped', async () => {
	const b = ready();
	let answer = (_: unknown) => {};
	post.mockReturnValue(new Promise((r) => (answer = r)));
	const asked = b.select('t', 'p', { id: 'o', meals: [] } as never);
	b.to = '2026-12-09';
	answer(quote);
	await asked;
	expect([b.chosen, b.requoted, b.step]).toEqual([null, null, 'room']);
});

test('the first search uses info.today plus 1 day and runs on arrival', async () => {
	const b = createBooking(() => info, 'a1', { preview: false });
	b.start()();
	await vi.waitFor(() => expect(b.searched).toBe(true));
	expect([b.from, b.to]).toEqual(['2026-12-02', '2026-12-03']);
	expect(paths()).toEqual(['/api/public/a1/availability']);
	expect(capture).toHaveBeenCalled();
});

test('preview mode never posts a booking or a waitlist entry, and skips attribution', async () => {
	const b = createBooking(() => info, 'a1', { preview: true });
	b.start()();
	await vi.waitFor(() => expect(b.searched).toBe(true));
	await b.select('t', 'p');
	[b.name, b.email] = ['Ana', 'ana@example.com'];
	await b.book();
	await b.joinWaitlist();
	expect(paths()).toEqual(['/api/public/a1/availability']);
	expect(capture).not.toHaveBeenCalled();
});

test('hotel policies list the structured fields in order and must be ticked when the hotel asks', () => {
	const site = { texts: { en: { policies: 'Quiet after 22:00', pets: 'No pets', checkOut: 'By 11:00' } }, policyAck: true };
	const b = createBooking(() => ({ ...info, site }) as unknown as Info, 'a1', { preview: false });
	expect(b.policyItems).toEqual([['checkOut', 'By 11:00'], ['pets', 'No pets'], ['policies', 'Quiet after 22:00']]);
	[b.name, b.email, b.kind] = ['Ana', 'ana@example.com', 'hotel'];
	expect(b.missing).toBe('Tick that you read the hotel policies');
	b.policiesRead = true;
	expect(b.missing).toBe('');
	const off = createBooking(() => ({ ...info, site: { ...site, policyAck: false } }) as unknown as Info, 'a1', { preview: false });
	[off.name, off.email, off.kind] = ['Ana', 'ana@example.com', 'hotel'];
	expect(off.missing).toBe('');
});

test('a booking carries the policy version the guest ticked, and none when the hotel does not ask', async () => {
	post.mockResolvedValue({ plans: { p: quote, q: quote }, code: 'X', total: 1, currency: 'USD', status: 'confirmed' });
	const sent = async (policyAck: boolean) => {
		post.mockClear();
		const b = createBooking(() => ({ ...info, site: { texts: {}, policyAck, policyVersion: 'v1' } }) as unknown as Info, 'a1', { preview: false });
		[b.from, b.to] = ['2026-12-02', '2026-12-03'];
		await b.search();
		b.select('t', 'p');
		[b.name, b.email, b.kind] = ['Ana', 'ana@example.com', 'hotel'];
		b.policiesRead = true;
		await b.book();
		return post.mock.calls.find((c) => c[0] === '/api/public/a1/bookings')?.[1] as { policyVersion?: string };
	};
	expect((await sent(true)).policyVersion).toBe('v1');
	expect((await sent(false)).policyVersion).toBeUndefined();
});

test('the Map line is kept out of the description and becomes the map point', () => {
	const site = { texts: { en: { description: 'A quiet house.\nMap: https://maps.example/x' } }, auto: {} };
	const b = createBooking(() => ({ ...info, site, visit: { mapUrl: '', whatsapp: '', checkOut: '12:00' } }) as unknown as Info, 'a1', { preview: false });
	expect(b.siteText('description')).toBe('A quiet house.');
	expect(b.mapUrl).toBe('https://maps.example/x');
});

test('a hotel text in another language than the guest chose gets a note', () => {
	const site = { texts: { en: { description: 'Quiet.' } }, auto: {} };
	const b = createBooking(() => ({ ...info, site }) as unknown as Info, 'a1', { preview: false });
	b.locale = 'en';
	expect(b.note('description')).toBe('');
	b.locale = 'de';
	expect(b.note('description')).toMatch(/only in/i);
	expect(b.note('nothing')).toBe('');
});

test('a party above every room type shows how to book more rooms and asks nothing', async () => {
	const big = { ...info, roomTypes: [{ id: 't', name: 'Deluxe', maxGuests: 3 }] } as unknown as Info;
	const b = createBooking(() => big, 'a1', { preview: false });
	[b.from, b.to, b.adults, b.children, b.rooms] = ['2026-12-02', '2026-12-03', '3', '4', '1'];
	await b.search();
	expect(b.error).toBe('No single room sleeps 7 guests. Try two or more rooms.');
	expect(post).not.toHaveBeenCalled();
});

test('a booking page opened without the proof asks for the email, and the email opens it', async () => {
	params.code = 'ABCD2345';
	get.mockRejectedValueOnce(new ApiError(403, 'proof_needed', 'x')).mockResolvedValue({ code: 'ABCD2345', status: 'confirmed', total: 100 });
	post.mockResolvedValue(undefined);
	const b = createBooking(() => info, 'a1', { preview: false });
	b.start();
	await vi.waitFor(() => expect(b.needsProof).toBe(true));
	expect([b.gone, b.made]).toEqual([false, null]);
	b.proofEmail = ' mai@hotel.com ';
	await b.prove();
	expect(post).toHaveBeenCalledWith('/api/public/a1/bookings/ABCD2345/verify', { email: 'mai@hotel.com' });
	expect([b.needsProof, b.made?.code]).toEqual([false, 'ABCD2345']);
	delete params.code;
});

test('a confirmation opened at its own address still names the email it went to', async () => {
	params.code = 'ABCD2345';
	get.mockResolvedValueOnce({ code: 'ABCD2345', status: 'confirmed', total: 100 });
	keepStay('ABCD2345', { from: '2026-12-02', to: '2026-12-03', adults: '2', children: '0', rooms: '1', email: 'ana@hotel.com' });
	const b = createBooking(() => info, 'a1', { preview: false });
	await b.start();
	await vi.waitFor(() => expect(b.made?.code).toBe('ABCD2345'));
	expect(b.email).toBe('ana@hotel.com');
	delete params.code;
});

test('a language in the link is kept, so the confirmation address speaks it too', () => {
	localStorage.removeItem('guest-locale');
	(page as unknown as { url: URL }).url = new URL('http://x/book/a1?lang=ur');
	const b = createBooking(() => info, 'a1', { preview: false });
	b.start();
	expect([b.locale, localStorage.getItem('guest-locale')]).toEqual(['ur', 'ur']);
	(page as unknown as { url: URL }).url = new URL('http://x/book/a1');
});

test('dates in the link that were refused are moved with a notice that goes when the guest picks dates', () => {
	const asked = (query: string) => {
		(page as unknown as { url: URL }).url = new URL(`http://x/book/a1${query}`);
		return createBooking(() => info, 'a1', { preview: false });
	};
	expect(asked('?checkin=2026-11-01&checkout=2026-11-03').moved).toBe(true);
	expect(asked('?checkin=2026-12-09&checkout=2026-12-05').moved).toBe(true);
	expect(asked('?guests=2').moved).toBe(false);
	const b = asked('?checkin=2026-12-09&checkout=2026-12-12');
	expect([b.moved, b.from]).toEqual([false, '2026-12-09']);
	const c = asked('?checkin=2026-11-01&checkout=2026-11-03');
	expect([c.from, c.to]).toEqual(['2026-12-02', '2026-12-03']);
	c.from = '2026-12-05';
	expect(c.moved).toBe(false);
	(page as unknown as { url: URL }).url = new URL('http://x/book/a1');
});

test('the reason the confirm button is off shows only after the guest touched the form', async () => {
	const b = ready();
	await b.search();
	await b.select('t', 'p');
	expect(b.missing).not.toBe('');
	expect(b.why).toBe('');
	b.touched = true;
	expect(b.why).toBe(b.missing);
	await b.select('t', 'q');
	expect([b.touched, b.why]).toEqual([false, '']);
});

test('an error code the page has no text for shows the generic text', async () => {
	post.mockRejectedValue(new ApiError(500, 'internal', 'x'));
	const b = ready();
	await b.search();
	expect(b.error).toBe('Something went wrong. Check your details and try again.');
});

test('a phone number needs 7 to 15 digits, and an empty one is allowed', () => {
	const b = createBooking(() => info, 'a1', { preview: false });
	expect(b.phoneBad).toBe(false);
	b.phone = '12';
	expect(b.phoneBad).toBe(true);
	b.phone = '+84 912 345 678';
	expect(b.phoneBad).toBe(false);
	b.phone = '1'.repeat(16);
	expect(b.phoneBad).toBe(true);
});

test('adults stop at what the largest room sleeps, with a note', () => {
	const big = { ...info, roomTypes: [{ id: 't', name: 'Deluxe', maxGuests: 3 }] } as unknown as Info;
	const b = createBooking(() => big, 'a1', { preview: false });
	b.adults = '14';
	expect(b.adults).toBe('3');
	expect(b.adultsCapped).toBe(true);
	b.adults = '2';
	expect(b.adultsCapped).toBe(false);
});

test('an extra the hotel named in English reads in the guest language when we have it', () => {
	const b = createBooking(() => info, 'a1', { preview: false });
	b.locale = 'zh-Hans';
	expect(b.extraName('Airport transfer')).not.toBe('Airport transfer');
	expect(b.extraName('Own extra of the hotel')).toBe('Own extra of the hotel');
});

test('plan names, bed lists and the amenity are shown in the guest language, and an unknown one stays as written', () => {
	const b = createBooking(() => info, 'a1', { preview: false });
	b.locale = 'vi';
	expect(b.planName('Non-refundable')).not.toBe('Non-refundable');
	expect(b.planName('Flexible')).not.toBe('Flexible');
	expect(b.planName('Honeymoon')).toBe('Honeymoon');
	expect(b.bedText('1 king bed')).toMatch(/^1 /);
	expect(b.bedText('1 king bed')).not.toContain('king bed');
	expect(b.bedText('2 single beds or 1 double')).not.toContain('single beds');
	expect(b.bedText('A big bed')).toBe('A big bed');
	expect(b.amenity('Rain shower')).not.toBe('Rain shower');
	b.locale = 'en';
	expect(b.bedText('2 single beds or 1 double')).toBe('2 single beds or 1 double bed');
});

test('the untranslated note shows once when the tagline and the description are both untranslated', () => {
	const b = createBooking(() => ({ ...info, defaultLocale: 'vi', site: { ...info.site, texts: { vi: { tagline: 'Xin chào', description: 'Mô tả' } } } }) as unknown as typeof info, 'a1', { preview: false });
	b.locale = 'en';
	expect(b.note('tagline') !== '' && b.note('description') === '').toBe(true);
});
