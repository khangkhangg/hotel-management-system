import { expect, test } from '@playwright/test';
import en from '../messages/guest.en.json' with { type: 'json' };
import { checkTheme } from './theme-checks';

test('elegant passes the theme checks at every width and in 3 languages', async ({ page }) => {
	test.setTimeout(600_000);
	await checkTheme(page, 'elegant');
});

// bookAs fills inline date fields, and Elegant picks dates in a sheet, so the journey is written out here.
test('a guest books Deluxe by bank transfer in elegant', async ({ page }) => {
	expect((await page.request.get('/api/test/clear-limits')).status()).toBe(204);
	expect((await page.request.get('/api/test/login?email=owner@hotel.com')).status()).toBe(204);
	const property = (await (await page.request.get('/api/properties')).json())[0].id as string;
	const csrf = (await (await page.request.get('/api/csrf')).json()).token as string;
	const set = async (theme: string) =>
		expect((await page.request.put('/api/site/theme', { data: { theme }, headers: { 'X-CSRF-Token': csrf, 'X-Property-Id': property } })).status()).toBe(204);
	const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);
	await set('elegant');
	try {
		await page.setViewportSize({ width: 1280, height: 900 });
		await page.goto('/book/main-hotel');
		await page.waitForLoadState('networkidle');
		await expect(page.locator('html')).toHaveAttribute('data-theme', 'elegant');
		await page.getByRole('button', { name: new RegExp(`^${en['guest.arriving']}`) }).click();
		const sheet = page.getByRole('dialog');
		for (const iso of [day(50), day(51)]) {
			while (!(await sheet.locator(`[data-day="${iso}"]`).count())) await sheet.getByRole('button', { name: en['guest.month.next'] }).click();
			await sheet.locator(`[data-day="${iso}"]`).click();
		}
		await sheet.getByRole('button', { name: en['guest.search'] }).click();
		const deluxe = page.locator('[data-part="room"]', { has: page.getByRole('heading', { name: 'Deluxe' }) });
		await deluxe.getByRole('button', { name: en['guest.select'] }).first().click();
		await page.getByLabel(en['guest.name']).fill('Theme Guest');
		await page.getByLabel(en['guest.email']).fill('theme.guest@example.com');
		await page.getByRole('radio', { name: new RegExp(en['guest.pay.bank_transfer']) }).check();
		await expect(page.locator('[data-part="summary"] [data-rule]')).toBeVisible();
		await page.getByRole('button', { name: en['guest.confirm'] }).click();
		await expect(page.locator('[data-part="confirmation"]')).toContainText(en['guest.done.code']);
	} finally {
		await set('classic');
	}
});
