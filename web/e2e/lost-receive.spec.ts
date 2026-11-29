import { expect, test } from '@playwright/test';
import { personPage } from './auto-helpers.ts';

test.skip(process.env.HOTEL_DEMO !== '1', 'needs the demo hotel (HOTEL_DEMO=1)');

// Lost-receive board: a valuable needs a safe, and the list says who took it in.
test('lost and found: a valuable needs a safe and shows who received it', async ({ browser, baseURL }) => {
	const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	await mai.page.goto('/lost-and-found');
	await mai.page.getByRole('button', { name: 'Log an item' }).first().click();
	await mai.page.getByLabel('What is it').fill('Gold watch');
	await mai.page.getByLabel('Valuable').check();
	const add = mai.page.getByRole('button', { name: 'Log item' });
	await expect(add).toBeDisabled();
	await expect(mai.page.getByText('Say which safe it is in')).toBeVisible();
	await mai.page.getByLabel('Kept in').fill('Safe 1');
	await expect(add).toBeEnabled();
	await add.click();
	const row = mai.page.getByRole('row', { name: /Gold watch/ });
	await expect(row.getByText('Mai Pham')).toBeVisible();
	await mai.ctx.close();
});

const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==', 'base64');

// Lost-log board: Found in, a photo, and Last guest for the desk and managers only.
test('lost and found: found in, a photo, and the last guest hidden from housekeeping', async ({ browser, baseURL }) => {
	const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	await mai.page.goto('/lost-and-found');
	await mai.page.getByRole('button', { name: 'Log an item' }).first().click();
	await mai.page.getByLabel('What is it').fill('Blue umbrella');
	await mai.page.getByLabel('Found in').fill('Room 207');
	await mai.page.getByLabel('Photo').setInputFiles({ name: 'umbrella.png', mimeType: 'image/png', buffer: png });
	await mai.page.getByRole('button', { name: 'Log item' }).click();
	const row = mai.page.getByRole('row', { name: /Blue umbrella/ });
	await expect(row.getByText('Room 207')).toBeVisible();
	await expect(row.getByRole('img', { name: 'Photo of Blue umbrella' })).toBeVisible();
	await expect(mai.page.getByRole('columnheader', { name: 'Last guest' })).toBeVisible();
	const tuan = await personPage(browser, baseURL, 'tuan@hotel.com', { width: 1280, height: 900 });
	await tuan.page.goto('/lost-and-found');
	await expect(tuan.page.getByText('Blue umbrella').first()).toBeVisible();
	await expect(tuan.page.getByRole('columnheader', { name: 'Last guest' })).toHaveCount(0);
	await mai.ctx.close();
	await tuan.ctx.close();
});
