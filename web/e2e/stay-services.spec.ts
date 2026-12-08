import { expect, test, type Page } from '@playwright/test';
import { addDays, api, book, hotelToday, loginAs } from './auto-helpers.ts';
import { themeNames } from '../src/lib/guest/themes/names.ts';

// The guest's "My stay" page from the QR in the room, and the services the guest asks for there.
const themes = themeNames;

async function sideways(page: Page, where: string) {
	const r = await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth);
	expect(r, `${where} scrolls sideways`).toBe(true);
}

test.describe.configure({ mode: 'serial' });

const spa = `Spa massage ${Date.now() % 100000}`;
let room = '';
let code = '';
let service = '';
let reservation = '';
let today = '';
let token = ''; // the sign-in is limited to 10 tries in 10 minutes, so the theme checks reuse this one

test('the owner sets up a service and a guest is put in a room', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	today = await hotelToday(page);
	const made = await api<{ id: string }>(page, 'POST', '/api/extras', {
		name: spa,
		kind: 'service',
		unit: 'per_person',
		price: 500000,
		description: 'One hour with a therapist, in your room or at the spa.',
		byRequest: true,
		needsSlot: true,
		leadHours: 0,
		openFrom: '09:00',
		openTo: '20:00',
		maxPerDay: 3
	});
	expect(made.status).toBe(201);
	service = made.body.id;
	reservation = await book(page, 'Ines Stay', today, addDays(today, 2));
	const cards = await api<{ hotel: string; rooms: { roomId: string; number: string; code: string }[] }>(page, 'GET', '/api/room-qr');
	expect(cards.status).toBe(200);
	// The first room of the booked type that takes the stay.
	let taken: { number: string; code: string } | undefined;
	for (const r of cards.body.rooms) {
		const assigned = await api(page, 'POST', `/api/reservations/${reservation}/assign`, { roomId: r.roomId, force: true, reason: 'test' });
		if (assigned.status === 204) {
			taken = r;
			break;
		}
	}
	expect(taken, 'a room that takes the stay').toBeTruthy();
	room = taken!.code;
	const res = await api<{ code: string }>(page, 'GET', `/api/reservations/${reservation}`);
	code = res.body.code;
	expect(code).toBeTruthy();
});

test('the guest opens the stay from the QR, asks for a service and the desk accepts', async ({ browser, baseURL }) => {
	const guest = await (await browser.newContext({ baseURL, viewport: { width: 390, height: 900 } })).newPage();
	await guest.goto(`/stay/${room}`);
	await expect(guest.getByRole('heading', { name: 'My stay' })).toBeVisible();
	await guest.getByLabel('Booking code').fill(code);
	await guest.getByLabel('Last name').fill('Stay');
	await guest.getByRole('button', { name: 'Open my stay' }).click();
	await expect(guest.getByRole('heading', { name: 'Today' })).toBeVisible();
	token = (await guest.evaluate((k) => localStorage.getItem(k), `guest-stay-token-${room}`)) ?? '';
	expect(token).toBeTruthy();
	await expect(guest.getByRole('heading', { name: spa })).toBeVisible();
	await sideways(guest, 'stay at 390');

	await guest.getByRole('listitem').filter({ hasText: spa }).getByRole('button', { name: 'Ask for this' }).click();
	await guest.getByRole('button', { name: /^Date/ }).click(); // the day is picked in the shared date sheet
	await guest.locator(`[data-day="${addDays(today, 1)}"]`).click();
	await guest.getByLabel('Number of people').fill('2');
	await guest.getByRole('button', { name: 'Send request' }).click();
	await expect(guest.getByText('Your request is sent')).toBeVisible();
	await expect(guest.getByText('Waiting for the hotel')).toBeVisible();

	const desk = await (await browser.newContext({ baseURL, viewport: { width: 1280, height: 900 } })).newPage();
	await loginAs(desk, 'daniel@hotel.com');
	await desk.goto('/inbox/services');
	await expect(desk.getByText(new RegExp(spa)).first()).toBeVisible();
	await desk.getByRole('button', { name: 'Confirm', exact: true }).first().click();
	await expect(desk.getByText('Confirmed. The guest is told.')).toBeVisible();

	await guest.reload();
	await expect(guest.getByText('Confirmed')).toBeVisible();
});

for (const theme of themes) {
	test(`the stay page reads well in the ${theme} theme at 390 and 1440`, async ({ browser, baseURL, page }) => {
		await loginAs(page, 'owner@hotel.com');
		expect((await api(page, 'PUT', '/api/site/theme', { theme })).status).toBe(204);
		try {
			for (const width of [390, 1440]) {
				const context = await browser.newContext({ baseURL, viewport: { width, height: 900 } });
				await context.addInitScript(([k, v]) => localStorage.setItem(k, v), [`guest-stay-token-${room}`, token]);
				const guest = await context.newPage();
				await guest.goto(`/stay/${room}`);
				await expect(guest.getByRole('heading', { name: 'Today' })).toBeVisible();
				await expect(guest.locator('html')).toHaveAttribute('data-theme', theme);
				await sideways(guest, `${theme} at ${width}`);
				await guest.screenshot({ path: `test-results/stay-${theme}-${width}.png`, fullPage: true });
				await guest.context().close();
			}
		} finally {
			// Later specs, such as the theme picker, expect the hotel on Classic.
			await api(page, 'PUT', '/api/site/theme', { theme: 'classic' });
		}
	});
}

test('the owner prints the room cards', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/setup/room-qr');
	await expect(page.getByRole('heading', { name: 'Room QR codes' })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Print room QR' }).first()).toBeVisible();
	await page.goto('/setup/services');
	await expect(page.getByText(spa)).toBeVisible();
});
