import { expect, test, type Page } from '@playwright/test';
import { api, personPage } from './auto-helpers.ts';

test.skip(process.env.HOTEL_DEMO !== '1', 'needs the demo hotel (HOTEL_DEMO=1)');

const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==', 'base64');

type Room = { id: string; number: string; status: string };

// A clean room to inspect, so the demo rooms other specs count on stay as they are. Setting a room to inspect opens a cleaning task, which is closed again at the end.
async function spareRoom(page: Page, skip: string[] = []) {
	const room = (await api<Room[]>(page, 'GET', '/api/rooms')).body.find((r) => r.status === 'clean' && !skip.includes(r.number))!;
	expect((await api(page, 'PATCH', `/api/rooms/${room.id}/status`, { status: 'inspect' })).status).toBe(204);
	return room;
}
async function closeTasks(page: Page, number: string) {
	const today = (await api<{ today: string }[]>(page, 'GET', '/api/properties')).body[0].today;
	const tasks = (await api<{ id: string; roomNumber: string; status: string }[]>(page, 'GET', `/api/housekeeping/tasks?date=${today}`)).body;
	for (const t of tasks.filter((x) => x.roomNumber === number && x.status !== 'done')) await api(page, 'PATCH', `/api/housekeeping/tasks/${t.id}`, { status: 'done' });
}

// Inspection-sheet, -sendback, -fixed-myself: a problem sends the room back and adds 15 min, unless it was fixed on the spot.
test('inspection: fixed it myself keeps the problem and passes the room, send back adds 15 min', async ({ browser, baseURL }) => {
	const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	const room = await spareRoom(mai.page);
	await mai.page.goto('/rooms');
	await mai.page.getByRole('button', { name: new RegExp(`Inspect room ${room.number}`) }).click();
	const sheet = mai.page.getByRole('dialog');
	for (const item of ['Bed made, linen fresh', 'Floor and surfaces clean', 'Supplies and minibar stocked', 'Lights, TV and air conditioning work']) await sheet.getByLabel(item).check({ force: true });
	await expect(sheet.getByText('adds 15 min')).toBeVisible();
	await expect(sheet.getByRole('button', { name: 'Send back (1 to fix)' })).toBeVisible();
	await sheet.locator('input[type=file]').setInputFiles({ name: 'tiles.png', mimeType: 'image/png', buffer: png });
	await sheet.getByLabel('Fixed it myself: bathroom').check({ force: true });
	// Saying it was fixed is not enough: the point still needs its pass tick.
	await expect(sheet.getByRole('button', { name: 'Pass inspection' })).toBeDisabled();
	await sheet.getByLabel('Bathroom clean, towels fresh').check({ force: true });
	await expect(sheet.getByText('adds 15 min')).toHaveCount(0);
	await sheet.getByRole('button', { name: 'Pass inspection' }).click();
	await expect(mai.page.getByText(`Room ${room.number} passed and is clean.`)).toBeVisible();
	const rooms = (await api<Room[]>(mai.page, 'GET', '/api/rooms')).body;
	expect(rooms.find((r) => r.number === room.number)?.status).toBe('clean');
	await closeTasks(mai.page, room.number);
	await mai.ctx.close();
});

// Inspection-offline: the sheet is filled with no signal, shows Ready (not sent yet) and is sent when the connection is back.
test('inspection: a sheet filled with no signal is sent when the connection is back', async ({ browser, baseURL }) => {
	test.setTimeout(180_000);
	const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	const tuan = await personPage(browser, baseURL, 'tuan@hotel.com');
	try {
		const room = await spareRoom(mai.page);
		await tuan.page.goto('/rooms');
		await expect(tuan.page.getByRole('button', { name: new RegExp(`Inspect room ${room.number}`) })).toBeVisible();
		await expect(tuan.page.locator('html[data-offline-ready="true"]')).toBeAttached({ timeout: 60_000 });
		await tuan.ctx.setOffline(true);
		await tuan.page.getByRole('button', { name: new RegExp(`Inspect room ${room.number}`) }).click();
		const sheet = tuan.page.getByRole('dialog');
		await expect(sheet.getByText('needs a connection')).toHaveCount(0);
		for (const item of ['Bed made, linen fresh', 'Bathroom clean, towels fresh', 'Floor and surfaces clean', 'Supplies and minibar stocked', 'Lights, TV and air conditioning work']) await sheet.getByLabel(item).check({ force: true });
		await sheet.getByRole('button', { name: 'Pass inspection' }).click();
		await expect(tuan.page.getByText('Ready (not sent yet)').first()).toBeVisible();
		await tuan.ctx.setOffline(false);
		await expect.poll(async () => (await api<Room[]>(mai.page, 'GET', '/api/rooms')).body.find((r) => r.number === room.number)?.status, { timeout: 30_000 }).toBe('clean');
		await closeTasks(mai.page, room.number);
	} finally {
		await mai.ctx.close();
		await tuan.ctx.close();
	}
});
