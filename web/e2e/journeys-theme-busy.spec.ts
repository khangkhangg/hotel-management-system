import { expect, test } from '@playwright/test';
import { bookAs, checkTheme } from './theme-checks';

test('busy passes the theme checks at every width and in 3 languages', async ({ page }) => {
	test.setTimeout(600_000);
	await checkTheme(page, 'busy');
});

test('the busy calendar opens upward from the bottom bar', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/book/main-hotel?preview=1&theme=busy');
	await page.waitForLoadState('networkidle');
	await page.locator('[data-part="date-open"]:visible').first().click();
	const sheet = await page.getByRole('dialog').boundingBox();
	const bar = await page.locator('[data-part="book-bar"]').boundingBox();
	expect(sheet!.y + sheet!.height).toBeLessThanOrEqual(bar!.y + 1);
});

test('a guest books Deluxe by bank transfer in busy', async ({ page }) => {
	await bookAs(page, 'busy');
});
