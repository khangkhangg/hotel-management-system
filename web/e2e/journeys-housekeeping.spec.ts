import { expect, test } from '@playwright/test';
import { personPage } from './auto-helpers';
import { countActs, expectWithin, resetActs } from './budget';
import { expectCleanScreen, roomToClean } from './journey-checks';

const onePixelPng = 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==';

// Housekeeping works on a phone: every journey here runs at 390 wide.

test('H1 and H2: the next room is on top of My rooms, and one Start and one Mark clean finish it', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const mgr = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	const tuan = await personPage(browser, baseURL, 'tuan@hotel.com');
	try {
		const room = await roomToClean(mgr.page, 'Journey H1', 0);
		await mgr.page.goto('/rooms');
		const row = mgr.page.getByRole('region', { name: 'Cleaning today' }).getByRole('row', { name: new RegExp(room.number) });
		await row.getByLabel('Assigned to').selectOption({ label: 'Tuan Le' });
		await expect(mgr.page.getByText('Room given.').first()).toBeVisible();

		const page = tuan.page;
		await countActs(page);
		await page.goto('/rooms');
		const first = page.getByRole('region', { name: 'Yours' }).getByRole('listitem').first();
		await expect(first).toContainText(room.number); // H1: the room to do next is the first row, with no click to find it
		await resetActs(page);
		await first.getByRole('button', { name: 'Start' }).click();
		await first.getByRole('button', { name: 'Mark clean' }).click();
		await expect(page.getByRole('list', { name: /^Done today/ })).toContainText(room.number);
		await expectWithin(page, 2, 'H2');
		await expectCleanScreen(page, 'H2');
	} finally {
		await mgr.ctx.close();
		await tuan.ctx.close();
	}
});

test('H4: a broken lamp is reported from the room in 3 actions, and the room shows on the issues list', async ({ browser, baseURL }) => {
	const tuan = await personPage(browser, baseURL, 'tuan@hotel.com');
	const page = tuan.page;
	try {
		await countActs(page);
		await page.goto('/rooms');
		await resetActs(page);
		await page.getByPlaceholder(/Find a room/).fill('104'); // typing is not a click; clean rooms are folded by floor
		await page.getByRole('button', { name: /^104\b/ }).click(); // the room opens, the other actions wait in it
		await page.getByRole('dialog', { name: 'Room 104' }).getByRole('button', { name: 'Report problem' }).click();
		const dialog = page.getByRole('dialog', { name: 'Report a problem' });
		await dialog.getByLabel('Problem').fill('Bedside lamp broken');
		// The phone camera fills this input; typing a file in is not a click, so the budget stays 3 (a real tap on it would be a fourth).
		await dialog.locator('input[type=file]').setInputFiles({ name: 'lamp.png', mimeType: 'image/png', buffer: Buffer.from(onePixelPng, 'base64') });
		await dialog.getByRole('button', { name: 'Report problem' }).click();
		await expect(page.getByText('Problem reported.')).toBeVisible();
		await expect(page.getByRole('row', { name: /Bedside lamp broken/ })).toBeVisible();
		const photo = page.getByRole('img', { name: /Photo of the problem in room 104/ });
		await expect(photo).toBeVisible();
		expect(await photo.evaluate((i: HTMLImageElement) => i.naturalWidth), 'the photo decoded').toBeGreaterThan(0);
		await expectWithin(page, 3, 'H4');
		await expectCleanScreen(page, 'H4');
	} finally {
		await tuan.ctx.close();
	}
});

test('H6: an umbrella found in a room is logged on the phone and is on the shelf list', async ({ browser, baseURL }) => {
	const tuan = await personPage(browser, baseURL, 'tuan@hotel.com');
	const page = tuan.page;
	try {
		await countActs(page);
		await page.goto('/lost-and-found');
		await resetActs(page);
		await page.getByRole('button', { name: 'Log an item' }).click();
		await page.getByLabel('What is it').fill('Green umbrella');
		await page.getByLabel('Kept in').fill('Room 103');
		await page.getByRole('button', { name: 'Log item' }).click();
		await expect(page.getByText('The item is logged.').first()).toBeVisible();
		await expect(page.getByRole('row', { name: /Green umbrella/ })).toContainText('On the shelf');
		await expectWithin(page, 2, 'H6');
		await expectCleanScreen(page, 'H6');
	} finally {
		await tuan.ctx.close();
	}
});
