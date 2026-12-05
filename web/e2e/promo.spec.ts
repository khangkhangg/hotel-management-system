import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

// A page that is still fading in fails the contrast check, so the pages here do not animate.
test.use({ reducedMotion: 'reduce' });

test('a manager creates a promo code, sees its effect, pauses and removes it', async ({ page }) => {
	await page.request.get('/api/test/login?email=mai@hotel.com');
	await page.goto('/prices/promo-codes');
	await expect(page.getByRole('heading', { name: 'No promo codes yet' })).toBeVisible();

	await page.getByRole('button', { name: 'New code' }).first().click();
	await page.getByLabel('Code', { exact: true }).fill('E2E10');
	await expect(page.getByText('Effect before you save')).toBeVisible();
	await expect(page.getByText(/show after one of your codes has been used/)).toBeVisible(); // the effect is worked out as soon as the code is valid
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	await page.getByRole('button', { name: 'Create code' }).click();

	await expect(page.getByText('E2E10 created.')).toBeVisible();
	await expect(page.getByRole('cell', { name: /E2E10/ }).first()).toBeVisible();
	await expect(page.getByRole('cell', { name: 'Active' })).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

	// no sideways scroll on a tablet or a phone
	for (const width of [744, 375]) {
		await page.setViewportSize({ width, height: 900 });
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
	}
	await page.setViewportSize({ width: 1280, height: 900 });

	await page.getByRole('button', { name: /^Edit/ }).click();
	await page.getByRole('switch', { name: 'Status' }).click();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByRole('cell', { name: 'Paused' })).toBeVisible();

	await page.getByRole('button', { name: /^Edit/ }).click();
	await page.getByRole('button', { name: 'Remove', exact: true }).click();
	await page.getByRole('button', { name: 'Remove code' }).click();
	await expect(page.getByRole('heading', { name: 'No promo codes yet' })).toBeVisible();
});
