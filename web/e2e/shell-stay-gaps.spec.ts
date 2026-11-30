import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	expect((await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`)).status()).toBe(204);
}

test('the desk sees the shift chip and finds guests and rooms from the header', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/today');
	await expect(page.locator('.topbar').getByRole('button', { name: /^(On shift since \d\d:\d\d|On break|Not clocked in)$/ })).toBeVisible();
	await page.keyboard.press('/');
	await page.getByRole('searchbox', { name: 'Search guest, code or phone' }).fill('10');
	await expect(page.getByRole('heading', { name: /^Rooms \(\d\)$/ })).toBeVisible();
});

test('the owner has no shift chip, and the phone sheet starts with the account rows', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.setViewportSize({ width: 320, height: 700 });
	await page.goto('/today');
	await expect(page.getByRole('button', { name: 'Not clocked in' })).toHaveCount(0);
	await expect(page.locator('.topbar').getByRole('button', { name: 'Search' })).toHaveCount(0);
	await page.getByRole('button', { name: 'More' }).click();
	const sheet = page.getByRole('dialog', { name: 'More' });
	await expect(sheet.getByRole('button', { name: 'Search' })).toBeVisible();
	await expect(sheet.getByRole('button', { name: 'Sign out' })).toBeVisible();
});
