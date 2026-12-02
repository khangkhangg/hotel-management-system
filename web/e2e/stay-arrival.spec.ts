import { expect, test } from '@playwright/test';
import { addDays, api, book, hotelToday, loginAs } from './auto-helpers';

// The guest's "My stay" page from the QR in the room shows the door code and the wifi card only once
// the desk has checked who they are and the arrival day has come.
const registration = {
	fullName: 'Ines Stay', dateOfBirth: '1990-04-02', sex: 'female', nationality: 'DE', documentType: 'passport', documentNumber: 'C01X00T47',
	documentExpiry: '2031-01-01', visaType: 'DN', visaExpiry: '2027-01-01', entryDate: '2026-12-09', portOfEntry: 'Noi Bai',
	purposeOfStay: 'tourism', arrivalTime: '15:30', requests: '', signedName: 'Ines Stay'
};

const sideways = (page: import('@playwright/test').Page) => page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth);

test('the room card on the stay page waits for the identity check, then shows the door code and the wifi QR', async ({ browser, baseURL, page }) => {
	await loginAs(page, 'owner@hotel.com');
	const today = await hotelToday(page);
	expect(
		(await api(page, 'PUT', '/api/arrival/settings', { releaseRule: 'arrival_day_after_id', keyText: 'Lift to the 3rd floor', wifiName: 'Hotel Guest', wifiPassword: 'pa:ss,1' })).status
	).toBe(204);
	const reservation = await book(page, 'Ines Stay', today, addDays(today, 2));
	const cards = await api<{ rooms: { roomId: string; number: string; code: string }[] }>(page, 'GET', '/api/room-qr');
	let taken: { roomId: string; number: string; code: string } | undefined;
	for (const r of cards.body.rooms) {
		const assigned = await api(page, 'POST', `/api/reservations/${reservation}/assign`, { roomId: r.roomId, force: true, reason: 'test' });
		if (assigned.status === 204) {
			taken = r;
			break;
		}
	}
	expect(taken, 'a room that takes the stay').toBeTruthy();
	expect((await api(page, 'PUT', `/api/arrival/rooms/${taken!.roomId}`, { pin: '4821', wifiName: '', wifiPassword: '', note: 'Key box by the lift' })).status).toBe(204);
	const code = (await api<{ code: string }>(page, 'GET', `/api/reservations/${reservation}`)).body.code;

	for (const width of [390, 1280]) {
		const guest = await (await browser.newContext({ baseURL, viewport: { width, height: 900 } })).newPage();
		await guest.goto(`/stay/${taken!.code}`);
		await guest.getByLabel('Booking code').fill(code);
		await guest.getByLabel('Last name').fill('Stay');
		await guest.getByRole('button', { name: 'Open my stay' }).click();
		await expect(guest.getByRole('heading', { name: 'Today' })).toBeVisible();
		if (width === 390) {
			await expect(guest.getByRole('heading', { name: 'Your room' })).toHaveCount(0);
			await expect(guest.getByText('4821')).toHaveCount(0);
			// The desk checks the identity; the card appears on the next look at the page.
			expect((await api(page, 'PUT', `/api/reservations/${reservation}/registration`, registration)).status).toBe(200);
			await guest.reload();
		}
		await expect(guest.getByRole('heading', { name: 'Your room' })).toBeVisible();
		await expect(guest.getByText('4821')).toBeVisible();
		await expect(guest.getByText('Key box by the lift')).toBeVisible();
		await expect(guest.getByText('Hotel Guest')).toBeVisible();
		await expect(guest.locator('.qr svg')).toBeVisible();
		expect(await sideways(guest), `stay page scrolls sideways at ${width}`).toBe(true);
		await guest.screenshot({ path: `test-results/stay-arrival-${width}.png`, fullPage: true });
		await guest.context().close();
	}
});
