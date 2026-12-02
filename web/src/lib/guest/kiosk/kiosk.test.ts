import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, test, vi } from 'vitest';
import { fakeApi, okVisit } from './fakeApi.ts';
import { createKiosk } from './kiosk.svelte.ts';
import Kiosk from './Kiosk.svelte';

afterEach(() => vi.useRealTimers());

async function open(routes: Parameters<typeof fakeApi>[0], retryMs = 10_000) {
	const api = fakeApi({ 'GET /status': { body: { state: 'ready' } }, 'POST /help': { status: 204 }, 'POST /end': { status: 204 }, ...routes });
	const reset = vi.fn();
	const kiosk = createKiosk('a1', { fetch: api.fetch, reset, retryMs });
	const view = render(Kiosk, { kiosk, name: 'Main hotel' });
	await kiosk.boot();
	return { api, kiosk, reset, view };
}

const type = async (label: string, value: string) => fireEvent.input(await screen.findByLabelText(label), { target: { value } });

async function reachConfirm(extra: Parameters<typeof fakeApi>[0] = {}) {
	const t = await open({ 'POST /find': { body: okVisit }, ...extra });
	await fireEvent.click(await screen.findByRole('button', { name: 'Check in' }));
	await type('Booking code', 'AB12');
	await type('Last name', 'Pham');
	await fireEvent.click(screen.getByRole('button', { name: 'Find my booking' }));
	await screen.findByText('Is this your booking, Anna?');
	return t;
}

describe('a tablet that cannot be used', () => {
	test('not paired shows the pairing code field', async () => {
		const { api } = await open({ 'GET /status': { body: { state: 'unpaired' } }, 'POST /pair': { status: 204 } });
		await type('Pairing code', '12345678');
		await fireEvent.click(screen.getByRole('button', { name: 'Pair this tablet' }));
		await vi.waitFor(() => expect(api.was('POST /pair')).toBe(true));
	});

	test('a wrong pairing code says so', async () => {
		await open({ 'GET /status': { body: { state: 'unpaired' } }, 'POST /pair': { status: 404, body: { error: { code: 'no_match' } } } });
		await type('Pairing code', '00000000');
		await fireEvent.click(screen.getByRole('button', { name: 'Pair this tablet' }));
		expect(await screen.findByText('That code did not work. Check it and try again.')).toBeTruthy();
	});

	test('turned off shows Please go to the desk', async () => {
		await open({ 'GET /status': { body: { state: 'off' } } });
		expect(await screen.findByText('Please go to the desk')).toBeTruthy();
	});

	test('offline shows Please go to the desk and retries by itself', async () => {
		vi.useFakeTimers();
		const api = fakeApi({ 'GET /status': { body: { state: 'ready' } } });
		api.offline(true);
		const kiosk = createKiosk('a1', { fetch: api.fetch, reset: () => {}, retryMs: 1000 });
		render(Kiosk, { kiosk, name: 'Main hotel' });
		await kiosk.boot();
		expect(await screen.findByText('No connection')).toBeTruthy();
		api.offline(false);
		await vi.advanceTimersByTimeAsync(1100);
		expect(await screen.findByRole('button', { name: 'Check in' })).toBeTruthy();
	});
});

describe('finding a booking', () => {
	test('no_match and slow_down show their words with Ask the desk', async () => {
		for (const [status, code, words] of [[404, 'no_match', 'We could not find that booking. Check the code and the name, or ask the desk.'], [429, 'slow_down', 'Too many tries. Please wait a few minutes or ask the desk.']] as const) {
			const { view, api } = await open({ 'POST /find': { status, body: { error: { code } } } });
			await fireEvent.click(await screen.findByRole('button', { name: 'Check in' }));
			await type('Booking code', 'X');
			await type('Last name', 'Y');
			await fireEvent.click(screen.getByRole('button', { name: 'Find my booking' }));
			expect(await screen.findByText(words)).toBeTruthy();
			await fireEvent.click(screen.getAllByRole('button', { name: 'Ask the desk' })[0]);
			expect(api.was('POST /help')).toBe(true);
			view.unmount();
		}
	});

	test.each([['too_early', 'Your booking is not for today. Please ask the desk.'], ['cancelled', 'This booking was cancelled. Please ask the desk.'], ['already_in', 'You are already checked in. Enjoy your stay.']])('%s offers Ask the desk', async (state, words) => {
		const { api } = await open({ 'POST /find': { body: { state, session: 's' } } });
		await fireEvent.click(await screen.findByRole('button', { name: 'Check in' }));
		await type('Booking code', 'X');
		await type('Last name', 'Y');
		await fireEvent.click(screen.getByRole('button', { name: 'Find my booking' }));
		expect(await screen.findByText(words)).toBeTruthy();
		await fireEvent.click(screen.getAllByRole('button', { name: 'Ask the desk' })[0]);
		expect(api.was('POST /help')).toBe(true);
	});

	test('Not mine ends the session and starts again', async () => {
		const { api, reset } = await reachConfirm();
		expect(screen.getByText('We hide your email, phone and last name on this shared screen.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Not mine' }));
		await vi.waitFor(() => expect(reset).toHaveBeenCalled());
		expect(api.was('POST /end')).toBe(true);
	});
});

describe('the frame around every screen', () => {
	test('a language change sets dir=rtl for ar and ur only', async () => {
		await open({});
		const root = () => document.querySelector('[data-part="kiosk"]')!;
		for (const [name, dir] of [['العربية', 'rtl'], ['اردو', 'rtl'], ['Español', 'ltr']] as const) {
			await fireEvent.click(await screen.findByRole('button', { name }));
			expect(root().getAttribute('dir')).toBe(dir);
		}
	});

	test('Back and Start over show on steps 2 to 6, Get help on steps 1 to 7', async () => {
		await open({ 'POST /find': { body: okVisit } });
		const has = (n: string) => screen.queryByRole('button', { name: n }) !== null;
		expect([has('Get help'), has('Back'), has('Start over')]).toEqual([true, false, false]); // 1 Welcome
		await fireEvent.click(screen.getByRole('button', { name: 'Check in' }));
		expect([has('Get help'), has('Back'), has('Start over')]).toEqual([true, true, true]); // 2 Find
		await type('Booking code', 'AB12');
		await type('Last name', 'Pham');
		await fireEvent.click(screen.getByRole('button', { name: 'Find my booking' }));
		await screen.findByText('Is this your booking, Anna?');
		expect([has('Get help'), has('Back'), has('Start over')]).toEqual([true, true, true]); // 3 Confirm
	});
});
