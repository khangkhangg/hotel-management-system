import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers.ts';

for (const [width, most] of [[744, 1], [390, 2]]) {
	test(`the invoice states take at most ${most} row(s) in Vietnamese at ${width}`, async ({ page }) => {
		await loginAs(page, 'owner@hotel.com');
		await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/money/invoices');
		const states = page.locator('.filters .segmented button');
		await expect(states).toHaveCount(5, { timeout: 20000 });
		const tops = await states.evaluateAll((els) => els.map((e) => e.getBoundingClientRect().top));
		expect(new Set(tops).size).toBeLessThanOrEqual(most);
		await page.screenshot({ path: `${process.env.SHOTS ?? 'test-results'}/invoices-after-${width}.png` });
	});
}
