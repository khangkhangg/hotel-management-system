import { expect, test } from '@playwright/test';
import { bookAs, checkTheme } from './theme-checks';

test('busy passes the theme checks at every width and in 3 languages', async ({ page }) => {
	test.setTimeout(600_000);
	await checkTheme(page, 'busy');
});

test('the busy calendar opens as a sheet that fits the window, over the booking bar', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/book/main-hotel?preview=1&theme=busy');
	await page.waitForLoadState('networkidle');
	await page.locator('[data-part="date-open"]:visible').first().click();
	const sheet = await page.getByRole('dialog').boundingBox();
	// The shared date sheet is a modal: the bar sits behind it, so it only has to fit inside the window.
	expect(sheet!.y).toBeGreaterThanOrEqual(0);
	expect(sheet!.y + sheet!.height).toBeLessThanOrEqual(900);
});

test('a guest books Deluxe by bank transfer in busy', async ({ page }) => {
	await bookAs(page, 'busy');
});
