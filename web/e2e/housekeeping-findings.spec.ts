import { expect, test } from '@playwright/test';
import { api, hotelToday, loginAs } from './auto-helpers';
import { expectCleanScreen } from './journey-checks';

test.skip(process.env.HOTEL_DEMO !== '1', 'needs the demo hotel (HOTEL_DEMO=1), which has cleaning tasks');

const shots = process.env.R9_DIR;
const shot = (page: import('@playwright/test').Page, name: string) => (shots ? page.screenshot({ path: `${shots}/${name}.png` }) : Promise.resolve());

test('the inspection sheet passes only when every point is ticked, and sending back is not the main button', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await loginAs(page, 'mai@hotel.com');
	const rooms = (await api<{ id: string; number: string; status: string }[]>(page, 'GET', '/api/rooms')).body;
	const room = rooms.find((r) => r.status === 'clean')!;
	expect((await api(page, 'PATCH', `/api/rooms/${room.id}/status`, { status: 'inspect' })).status).toBeLessThan(300);
	await page.goto(`/rooms?room=${room.number}`);
	await page.getByRole('dialog').getByRole('button', { name: /Inspect room/ }).click();
	const sheet = page.getByRole('dialog', { name: new RegExp(`Inspect room ${room.number}`) });
	const pass = sheet.getByRole('button', { name: 'Pass inspection' });
	const back = sheet.getByRole('button', { name: /Send back/ });
	await expect(pass).toBeDisabled();
	await expect(back).toHaveClass(/secondary/);
	await expect(sheet.getByText('Tick every point to pass the room.')).toBeVisible();
	await expect(sheet.getByText(/Also tick Fixed it myself/)).toBeVisible();
	await shot(page, 'hk-inspect-untouched');
	for (const box of await sheet.getByRole('checkbox', { name: /Fixed it myself/ }).all()) await box.check({ force: true });
	await expect(pass).toBeDisabled();
	for (const box of await sheet.locator('.point').all()) await box.getByRole('checkbox').first().check({ force: true });
	await expect(pass).toBeEnabled();
	await expect(back).toHaveCount(0);
	await shot(page, 'hk-inspect-fixed');
});

test('a sheet with no action has no empty footer strip', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await loginAs(page, 'mai@hotel.com');
	const room = (await api<{ number: string; status: string }[]>(page, 'GET', '/api/rooms')).body.find((r) => r.status === 'clean')!;
	await page.goto(`/rooms?room=${room.number}`);
	const sheet = page.getByRole('dialog');
	await expect(sheet.getByText('Other actions')).toBeVisible();
	await expect(sheet.locator('footer')).toBeHidden();
	await shot(page, 'hk-sheet-done');
});

test('the housekeeper with no room has space above Open room list', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await loginAs(page, 'tuan@hotel.com');
	await page.goto('/today');
	const text = page.getByText('No rooms assigned to you');
	const link = page.getByRole('link', { name: 'Open rooms' });
	await expect(link).toBeVisible();
	await expectCleanScreen(page, 'housekeeper today');
	await shot(page, 'hk-today');
	const a = (await text.boundingBox())!;
	const b = (await link.boundingBox())!;
	expect(b.y - (a.y + a.height)).toBeGreaterThanOrEqual(8);
});

for (const width of [390, 1280]) {
	test(`the kitchen page names the day it shows and keeps its buttons with the content at ${width}`, async ({ page }) => {
		await page.setViewportSize({ width, height: 844 });
		await loginAs(page, 'mai@hotel.com');
		await page.goto('/meals');
		const next = page.getByRole('button', { name: 'Next day' });
		await expect(next).toBeVisible();
		// Early in the day the page opens on today, late at night on tomorrow.
		if (await page.getByRole('heading', { name: 'Meals today', level: 1 }).count()) await next.click();
		await expect(page.getByRole('heading', { name: 'Meals tomorrow', level: 1 })).toBeVisible();
		const refresh = (await page.getByRole('button', { name: 'Refresh' }).boundingBox())!;
		const title = (await page.getByRole('heading', { name: 'Meals tomorrow' }).boundingBox())!;
		expect(Math.abs(refresh.x - title.x)).toBeLessThanOrEqual(1);
		await shot(page, `hk-meals-${width}`);
	});
}

test('the open issue warning shows what is wrong', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await loginAs(page, 'mai@hotel.com');
	const today = await hotelToday(page);
	const task = (await api<{ roomId: string; roomNumber: string; status: string }[]>(page, 'GET', `/api/housekeeping/tasks?date=${today}`)).body.find((t) => t.status === 'todo')!;
	expect((await api(page, 'POST', '/api/maintenance-tickets', { roomId: task.roomId, description: 'Tap drips in the bathroom' })).status).toBe(201);
	await page.goto('/rooms');
	await page.getByRole('button', { name: new RegExp(`^Start( anyway)? ${task.roomNumber}$`) }).filter({ visible: true }).first().click();
	await expect(page.getByRole('dialog').getByText('Tap drips in the bathroom')).toBeVisible();
	await shot(page, 'hk-issue-warning');
});
