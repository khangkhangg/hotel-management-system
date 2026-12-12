import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers.ts';

for (const width of [1280, 390]) {
	test(`the night price panel explains itself in Vietnamese at ${width}`, async ({ page }) => {
		await loginAs(page, 'owner@hotel.com');
		await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/prices/rates');
		await page.waitForLoadState('networkidle');
		const cell = width === 1280 ? page.locator('.cell').nth(1) : page.locator('button.card').first();
		await cell.click();
		const panel = page.getByRole('dialog');
		const field = panel.getByLabel('Giá đêm này');
		await expect(field).toBeVisible();
		await expect(panel).not.toContainText(/Occupancy is|competitors you entered|you set is/);
		const save = panel.locator('button[form="night-form"]');
		await field.fill('abc');
		await expect(field).toHaveValue('abc');
		await expect(panel.getByText(/Chỉ nhập chữ số/)).toBeVisible();
		await field.fill('0');
		await expect(panel.getByText(/Giá phải lớn hơn 0/)).toBeInViewport();
		await expect(save).toBeDisabled();
		const box = (await save.boundingBox())!;
		expect(box.height).toBeLessThanOrEqual(56);
		await page.screenshot({ path: `${process.env.SHOTS ?? 'test-results'}/price-panel-zero-${width}.png` });
	});
}
