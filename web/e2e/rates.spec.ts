import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

test('the old grid address lands on Prices', async ({ page }) => {
	await page.request.get('/api/test/login?email=rita@hotel.com');
	await page.goto('/prices/grid');
	await expect(page).toHaveURL('/prices/rates');
	await expect(page.getByRole('heading', { name: 'Prices', level: 1 })).toBeVisible();
});

test('a click on a night opens its panel and the price can be changed', async ({ page }) => {
	await page.request.get('/api/test/login?email=rita@hotel.com');
	await page.goto('/prices/rates');
	const cell = page.getByRole('button', { name: /^Deluxe, .*₫\d+/ }).nth(1);
	const was = ((await cell.textContent()) ?? '').match(/₫([\d,.]+[KM]?)/)![1].replace(/,/g, '').replace(/^([\d.]+)([KM])$/, (_, n, u) => String(Number(n) * (u === 'K' ? 1e3 : 1e6)));
	await cell.click();
	const dialog = page.getByRole('dialog');
	await expect(dialog.getByText('Booked', { exact: true })).toBeVisible();
	await expect(dialog.getByText('Whole hotel')).toBeVisible();
	await expect(dialog.getByText('Limits', { exact: true })).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	await dialog.getByLabel('Price for this night').fill('150');
	await expect(dialog.getByText(/if the \d+ left sell/)).toBeVisible();
	await dialog.getByRole('button', { name: /^Save ₫150 for / }).click();
	await expect(page.getByText(/Price changed for /)).toBeVisible();
	await page.getByRole('button', { name: /^Deluxe, .*₫150/ }).first().click();
	await page.getByRole('dialog').getByLabel('Price for this night').fill(was);
	await page.getByRole('dialog').getByRole('button', { name: /^Save / }).click();
});

test('Fridays and Saturdays are selected together and set from one panel', async ({ page }) => {
	await page.request.get('/api/test/login?email=rita@hotel.com');
	await page.goto('/prices/rates');
	await page.getByRole('button', { name: 'Select Fridays and Saturdays' }).click();
	await expect(page.getByRole('status').filter({ hasText: /nights selected/ })).toBeVisible();
	await page.getByRole('button', { name: 'Set rates' }).first().click();
	const dialog = page.getByRole('dialog');
	await expect(dialog.getByLabel('Deluxe')).toBeVisible();
	await expect(dialog.getByText('Leave a room type empty to keep its price.')).toBeVisible();
	await dialog.getByRole('button', { name: 'Cancel' }).click();
});

test('the list view shows the next 30 nights of one room type', async ({ page }) => {
	await page.request.get('/api/test/login?email=rita@hotel.com');
	await page.goto('/prices/rates');
	await page.getByRole('button', { name: 'List', exact: true }).click();
	await expect(page.getByText(/next 30 nights/)).toBeVisible();
	await page.getByRole('button', { name: 'Suite', exact: true }).click();
	await expect(page.getByText(/^Suite, next 30 nights/)).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});

for (const width of [375, 744]) {
	test(`no sideways scroll at ${width}`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await page.request.get('/api/test/login?email=rita@hotel.com');
		await page.goto('/prices/rates');
		await expect(page.getByRole('heading', { name: 'Prices', level: 1 })).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
		expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	});
}
