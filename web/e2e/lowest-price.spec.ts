import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers.ts';

test.use({ reducedMotion: 'reduce' });

for (const width of [1280, 390]) {
	test(`the owner sets and clears the lowest price of a rate plan at ${width}`, async ({ page }) => {
		await loginAs(page, 'owner@hotel.com');
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/prices/plans');
		await page.getByRole('button', { name: 'Lowest price' }).first().click();
		const panel = page.getByRole('dialog');
		const field = panel.getByRole('textbox', { name: 'Lowest price' });
		await field.fill('1234567');
		await expect(field).toHaveValue('1,234,567');
		await panel.getByRole('button', { name: 'Save' }).click();
		await expect(page.getByText(/Lowest price of .+ saved\./)).toBeVisible();
		await expect(page.getByText(/1\.23M/).first()).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
		await page.screenshot({ path: `${process.env.SHOTS ?? 'test-results'}/lowest-price-${width}.png` });
		// leave the hotel as it was found
		await page.getByRole('button', { name: 'Lowest price' }).first().click();
		await field.fill('');
		await panel.getByRole('button', { name: 'Save' }).click();
		await expect(page.getByText(/Lowest price of .+ saved\./).last()).toBeVisible();
	});
}
