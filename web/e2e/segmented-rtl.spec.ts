import { expect, test } from '@playwright/test';

// The mark of the selected choice belongs to its own button, so right to left cannot put it on another one.
test('the selected segment carries its own mark, right to left too, and it is not a second filled button', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.setViewportSize({ width: 744, height: 900 });
	await page.goto('/money/reports');
	const chosen = page.locator('.segmented button[aria-pressed="true"], .segmented button[aria-selected="true"]');
	await expect(chosen.first()).toBeVisible();
	await page.evaluate(() => (document.documentElement.dir = 'rtl'));
	for (const b of await chosen.all()) {
		await expect(b).not.toHaveCSS('box-shadow', 'none');
		const bg = await b.evaluate((e) => getComputedStyle(e).backgroundColor);
		expect(bg).toBe('rgb(255, 255, 255)');
	}
	for (const b of await page.locator('.segmented button[aria-pressed="false"], .segmented button[aria-selected="false"]').all()) await expect(b).toHaveCSS('box-shadow', 'none');
	await expect(page.locator('.segmented .thumb')).toHaveCount(0);
});
