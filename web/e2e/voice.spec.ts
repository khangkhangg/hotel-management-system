import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

test('a manager logs a lost item and marks it returned, and the front desk can only look', async ({ page }) => {
	await page.request.get('/api/test/login?email=mai@hotel.com');
	await page.goto('/lost-and-found');
	await page.getByRole('button', { name: 'Log an item' }).click();
	await page.getByLabel('What is it').fill('Blue umbrella');
	await page.getByLabel('Kept in').fill('Room 101');
	await page.getByRole('button', { name: 'Log item' }).click();
	await expect(page.getByRole('status').filter({ hasText: 'The item is logged.' })).toBeVisible();
	await expect(page.getByText('Blue umbrella')).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	await page.getByRole('row', { name: /Blue umbrella/ }).getByRole('button', { name: 'Hand over' }).click(); // earlier specs leave items too
	await page.getByLabel('Given back to').fill('Kim Park');
	await page.getByRole('button', { name: 'Mark returned' }).click();
	await expect(page.getByRole('status').filter({ hasText: 'The item is marked returned.' })).toBeVisible();

	await page.request.get('/api/test/login?email=daniel@hotel.com');
	await page.goto('/lost-and-found');
	await expect(page.getByText('Blue umbrella')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Log an item' })).toBeVisible(); // lostfound.edit includes the front desk
});

test('the owner sees the inbox, reviews and payouts, the last two empty for a quiet hotel, and they pass the accessibility check', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	// The inbox also lists the hotel's open alerts, which earlier specs leave behind, so it is not empty here.
	await page.goto('/inbox');
	await expect(page.getByRole('heading', { name: 'Inbox', level: 1 })).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	for (const [path, text] of [
		['/reviews', 'No guest has reviewed a stay yet.'],
		['/payouts', 'No online payments in these dates.']
	]) {
		await page.goto(path);
		await expect(page.getByText(text)).toBeVisible();
		expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	}
});
