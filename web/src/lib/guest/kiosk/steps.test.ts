import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';
import { fakeApi, okVisit } from './fakeApi.ts';
import { createKiosk } from './kiosk.svelte.ts';
import Kiosk from './Kiosk.svelte';

const both = { ...okVisit, done: [{ firstName: 'Anna' }, { firstName: 'Ben' }] };
const finishBody = { firstName: 'Anna', room: '204', keyText: 'At the desk', wifiName: 'MainHotel-Guest', wifiPassword: 'sample-2026', breakfast: '07:00 to 10:00' };

beforeEach(() => {
	// jsdom has no canvas: a pen that records nothing is enough for the pad
	HTMLCanvasElement.prototype.getContext = vi.fn(() => ({ beginPath() {}, moveTo() {}, lineTo() {}, stroke() {}, clearRect() {}, scale() {}, fillRect() {}, drawImage() {}, getImageData: () => ({ data: [] }) })) as never;
	HTMLCanvasElement.prototype.toDataURL = () => 'data:image/png;base64,iVBORw0KGgo=';
});
afterEach(() => vi.restoreAllMocks());

async function guestsScreen(visit: object, routes: Parameters<typeof fakeApi>[0] = {}) {
	const api = fakeApi({ 'GET /status': { body: { state: 'ready' } }, 'POST /find': { body: visit }, 'POST /help': { status: 204 }, 'POST /end': { status: 204 }, ...routes });
	const reset = vi.fn();
	const kiosk = createKiosk('a1', { fetch: api.fetch, reset });
	render(Kiosk, { kiosk, name: 'Main hotel' });
	await kiosk.boot();
	await fireEvent.click(await screen.findByRole('button', { name: 'Check in' }));
	await fireEvent.input(await screen.findByLabelText('Booking code'), { target: { value: 'AB12' } });
	await fireEvent.input(screen.getByLabelText('Last name'), { target: { value: 'Pham' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Find my booking' }));
	await fireEvent.click(await screen.findByRole('button', { name: 'Yes, this is mine' }));
	return { api, kiosk, reset };
}

async function signScreen(visit: object = both, routes: Parameters<typeof fakeApi>[0] = {}) {
	const t = await guestsScreen(visit, routes);
	await fireEvent.click(await screen.findByRole('button', { name: 'Continue to sign' }));
	await screen.findByText('House rules');
	return t;
}

const stroke = async () => {
	const pad = document.querySelector('canvas')!;
	await fireEvent.pointerDown(pad);
	await fireEvent.pointerMove(pad);
	await fireEvent.pointerUp(pad);
};

describe('guests and ID', () => {
	test('saved guests are ticked and not editable, and the next one gets a form', async () => {
		await guestsScreen(okVisit);
		expect(screen.getByText('Anna')).toBeTruthy();
		expect(screen.getByText('Done online')).toBeTruthy();
		expect(screen.getByRole('heading', { name: 'Guest 2, your ID details' })).toBeTruthy();
		expect(screen.getAllByLabelText(/Full name/)).toHaveLength(1);
		expect(document.querySelector('input[autocomplete="off"]')).toBeTruthy();
		expect(document.querySelector('input[type="file"]')!.getAttribute('capture')).toBe('environment');
	});

	test('a missing field is named', async () => {
		const { api } = await guestsScreen(okVisit);
		await fireEvent.click(screen.getByRole('button', { name: 'Save guest 2' }));
		expect(await screen.findByText(/Please fill in: Full name/)).toBeTruthy();
		expect(api.was('PUT /people')).toBe(false);
	});

	test('an unreadable photo says so and sends the guest to the desk', async () => {
		await guestsScreen(okVisit);
		const file = new File(['x'], 'x.gif', { type: 'image/gif' });
		await fireEvent.change(document.querySelector('input[type="file"]')!, { target: { files: [file] } });
		expect((await screen.findByRole('alert')).textContent).toMatch(/png or jpeg/);
		expect(screen.getByText('Show your passport at the desk.')).toBeTruthy();
	});

	test('saving the last guest offers Continue to sign', async () => {
		await guestsScreen(both);
		expect(screen.getByRole('button', { name: 'Continue to sign' })).toBeTruthy();
	});
});

describe('rules and signature', () => {
	test('Sign and continue waits for consent and a stroke, and Clear empties the pad', async () => {
		await signScreen();
		const go = screen.getByRole('button', { name: 'Sign and continue' }) as HTMLButtonElement;
		expect(go.disabled).toBe(true);
		await fireEvent.click(screen.getByLabelText('I accept the house rules, and the hotel may keep my details.'));
		expect(go.disabled).toBe(true);
		await stroke();
		expect(go.disabled).toBe(false);
		await fireEvent.click(screen.getByRole('button', { name: 'Clear' }));
		expect(go.disabled).toBe(true);
	});

	test('Sign on paper at the desk finishes without a signature', async () => {
		const { api } = await signScreen(both, { 'POST /finish': { body: finishBody } });
		await fireEvent.click(screen.getByRole('button', { name: 'Sign on paper at the desk' }));
		expect(await screen.findByText('Show your passport at the desk')).toBeTruthy();
		expect(api.was('POST /sign')).toBe(false);
		expect(api.calls.find((c) => c.key === 'POST /finish')!.body).toEqual({ paper: true });
	});
});

async function signed() {
	await fireEvent.click(screen.getByLabelText('I accept the house rules, and the hotel may keep my details.'));
	await stroke();
	await fireEvent.click(screen.getByRole('button', { name: 'Sign and continue' }));
}

describe('pay and done', () => {
	test('a null due skips Pay', async () => {
		await signScreen(both, { 'POST /sign': { status: 204 }, 'POST /finish': { body: finishBody } });
		await signed();
		expect(await screen.findByText('Your room')).toBeTruthy();
		expect(screen.queryByText('Pay for your stay')).toBeNull();
	});

	test('Pay shows the amount and has no input and no QR', async () => {
		await signScreen({ ...both, due: { amount: 12000, currency: 'USD' } }, { 'POST /sign': { status: 204 }, 'POST /finish': { body: finishBody } });
		await signed();
		expect(await screen.findByText('Pay for your stay')).toBeTruthy();
		expect(screen.getByText('$120.00')).toBeTruthy();
		const main = document.querySelector('main')!;
		expect(main.querySelector('input, textarea, select, canvas, img, svg')).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Pay at the desk' }));
		expect(await screen.findByText('Your room')).toBeTruthy();
	});

	test('Done shows the room, key, Wi-Fi and breakfast, and a null room says it is not ready', async () => {
		await signScreen(both, { 'POST /sign': { status: 204 }, 'POST /finish': { body: finishBody } });
		await signed();
		for (const text of ['Arrival information', '204', 'At the desk', 'MainHotel-Guest', 'Password: sample-2026', '07:00 to 10:00']) expect(await screen.findByText(text)).toBeTruthy();
	});

	test('a room that is not ready says so', async () => {
		await signScreen(both, { 'POST /sign': { status: 204 }, 'POST /finish': { body: { ...finishBody, room: null } } });
		await signed();
		expect(await screen.findByText('Your room is not ready yet. The desk will tell you how long to wait.')).toBeTruthy();
	});
});

describe('trouble', () => {
	test('a lost connection keeps the form and offers retry', async () => {
		const { api } = await guestsScreen(okVisit);
		for (const [label, value] of [[/Full name/, 'Ben Meyer'], [/Date of birth/, '1990-04-02'], [/Nationality/, 'DE'], [/Document number/, 'D22']] as const) await fireEvent.input(screen.getByLabelText(label), { target: { value } });
		await fireEvent.change(screen.getByLabelText(/Sex/), { target: { value: 'male' } });
		await fireEvent.change(screen.getByLabelText(/Document type/), { target: { value: 'passport' } });
		api.offline(true);
		await fireEvent.click(screen.getByRole('button', { name: 'Save guest 2' }));
		expect(await screen.findByText('The connection was lost. Your answers are still here.')).toBeTruthy();
		expect((screen.getByLabelText(/Full name/) as HTMLInputElement).value).toBe('Ben Meyer');
		expect(screen.getByRole('button', { name: 'Try again' })).toBeTruthy();
	});

	test('session_over returns to Welcome', async () => {
		const { reset } = await signScreen(both, { 'POST /sign': { status: 401, body: { error: { code: 'session_over' } } } });
		await signed();
		await vi.waitFor(() => expect(reset).toHaveBeenCalled());
		expect(await screen.findByRole('button', { name: 'Check in' })).toBeTruthy();
	});

	test('Get help tells the desk and Back to my check-in returns', async () => {
		const { api } = await guestsScreen(okVisit);
		await fireEvent.click(screen.getByRole('button', { name: 'Get help' }));
		expect(await screen.findByText('Help is on the way')).toBeTruthy();
		expect(api.was('POST /help')).toBe(true);
		await fireEvent.click(screen.getByRole('button', { name: 'Back to my check-in' }));
		expect(await screen.findByRole('heading', { name: 'Guest 2, your ID details' })).toBeTruthy();
	});
});
