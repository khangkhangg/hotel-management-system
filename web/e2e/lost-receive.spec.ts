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
