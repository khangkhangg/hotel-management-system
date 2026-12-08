import { expect, test } from '@playwright/test';

test('a shared link with checkin, checkout and guests opens the booking page on those dates', async ({ page }) => {
	await page.goto('/book/main-hotel?checkin=2027-01-10&checkout=2027-01-13&guests=3');
	await page.waitForLoadState('networkidle');
	await page.getByRole('button', { name: /^(Arrive|Change)/ }).first().click();
	await expect(page.locator('[data-day="2027-01-10"]')).toHaveAttribute('aria-pressed', 'true');
	await expect(page.locator('[data-day="2027-01-13"]')).toHaveAttribute('aria-pressed', 'true');
});
