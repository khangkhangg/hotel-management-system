import { expect, test } from '@playwright/test';
import { addDays, addRoom, api, hotelToday, personPage } from './auto-helpers';
import { countActs, expectWithin, resetActs } from './budget';
import { expectCleanScreen } from './journey-checks';

test('X2: a booking from an OTA arrives with no room, Today lists it with 0 clicks, and the desk rooms it in 3', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const mgr = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	const lan = await personPage(browser, baseURL, 'lan@hotel.com', { width: 1280, height: 900 });
	try {
		// The manager connected the hotel to a booking site and mapped one rate plan to its room and rate codes.
		const types = (await api<{ id: string }[]>(mgr.page, 'GET', '/api/room-types')).body;
		const plans = (await api<{ id: string; roomTypeId: string; name: string }[]>(mgr.page, 'GET', '/api/rate-plans')).body;
		const plan = plans.find((p) => p.roomTypeId === types[0].id && p.name === 'Flexible')!; // other specs add plans with no price
		expect((await api(mgr.page, 'PUT', '/api/channel', { mode: 'direct', provider: 'fake', externalHotelId: 'H-X2', enabled: true })).status).toBe(200);
		expect((await api(mgr.page, 'PUT', '/api/channel/map', { ratePlanId: plan.id, externalRoomId: 'R1', externalRateId: 'P1' })).status).toBe(200);

		await addRoom(); // earlier specs can sell out tonight, and the import refuses to overbook
		// The site hands over a booking for tonight. The import is the real code; only the other side is a stand-in.
		const today = await hotelToday(mgr.page);
		// a new id and name each run: on a database that was used before, the old booking is already imported and would match the row too
		const run = Date.now().toString(36);
		const guest = `Journey Ota ${run}`;
		const imported = await lan.page.request.get(`/api/test/ota-booking?id=OTA-X2-${run}&guest=${encodeURIComponent(guest)}&from=${today}&to=${addDays(today, 1)}`);
		expect(((await imported.json()) as { pulled: number }).pulled, 'the booking was imported').toBe(1);

		await countActs(lan.page);
		await lan.page.goto('/today');
		const row = lan.page.getByRole('row', { name: guest });
		await expect(row).toBeVisible();
		await expect(row).toContainText('No room yet');
		await expectWithin(lan.page, 0, 'X2 see it');

		await resetActs(lan.page);
		// until the free rooms answer, the list still offers rooms that other stays hold, and the first one may be taken
		const freeRooms = lan.page.waitForResponse((r) => r.url().includes('/free-rooms'));
		await row.getByRole('button', { name: 'Assign room' }).click();
		const panel = lan.page.getByRole('dialog', { name: guest });
		await freeRooms;
		await lan.page.evaluate(() => new Promise((done) => requestAnimationFrame(done)));
		await panel.getByRole('combobox', { name: 'Room' }).selectOption({ index: 1 });
		await panel.getByRole('button', { name: 'Assign room' }).click();
		await panel.getByRole('button', { name: /^(Take .* and check in|Check in)$/ }).click();
		await expect(panel.getByText('Checked in', { exact: true })).toBeVisible();
		await expectWithin(lan.page, 3, 'X2 room it');
		await expectCleanScreen(lan.page, 'X2');
	} finally {
		await mgr.ctx.close();
		await lan.ctx.close();
	}
});
