import { expect, test } from '@playwright/test';

test('the compare table keeps the property name in view while it scrolls on a phone', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	expect((await page.request.get('/api/test/login?email=owner@hotel.com')).status()).toBe(204);
	await page.goto('/group');
	const box = page.getByRole('region', { name: 'Compare properties' });
	const name = box.getByRole('rowheader', { name: 'Main hotel' });
	await expect(name).toHaveCSS('position', 'sticky');
	expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);
});
