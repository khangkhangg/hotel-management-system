import { expect, test } from '@playwright/test';

test('a shared link with checkin, checkout and guests opens the booking page on those dates', async ({ page }) => {
	await page.goto('/book/main-hotel?checkin=2027-01-10&checkout=2027-01-13&guests=3');
	await page.waitForLoadState('networkidle');
	const change = page.getByRole('button', { name: /Change$/ });
	if (await change.isVisible()) await change.click();
	await expect(page.getByLabel('Arrival')).toHaveValue('2027-01-10');
	await expect(page.getByLabel('Departure')).toHaveValue('2027-01-13');
});
