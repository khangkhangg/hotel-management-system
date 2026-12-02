import { expect, test } from '@playwright/test';

test('an address that is not a screen is a 404 with plain words, for staff and for guests', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	const staff = await page.goto('/nope-page');
	expect(staff?.status()).toBe(404);
	await expect(page.getByRole('heading', { name: 'We could not find this page' })).toBeVisible();
	await expect(page.getByText(/^You cannot open /)).toHaveCount(0);
	await expect(page).toHaveTitle(/We could not find this page · /);

	const guest = await page.goto('/book/nope');
	expect(guest?.status()).toBe(404);
	await expect(page.getByRole('heading', { name: 'We could not find this hotel' })).toBeVisible();
	await expect(page).toHaveTitle(/\S/);
});

test('the Team screen title uses the same separator as every other screen', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.goto('/team');
	await expect(page).toHaveTitle(/ · Hotel PMS$/);
});
