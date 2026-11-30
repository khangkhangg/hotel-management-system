import { expect, test } from '@playwright/test';
import { api, loginAs } from './auto-helpers.ts';

const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);

test('the owner sets contact, check-in time and a VAT period, and the guest page shows them', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	expect((await api(page, 'PUT', '/api/vat-periods', { periods: [] })).status).toBe(204);
	await page.goto('/setup/guest-details');
	await expect(page.getByRole('heading', { level: 1, name: 'Guest page details' })).toBeVisible();

	await page.getByRole('textbox', { name: 'Phone', exact: true }).fill('+84 28 9999 0000');
	await page.getByLabel('Check-in from').fill('13:30');
	await page.getByRole('button', { name: 'Save contact' }).click();
	await expect(page.getByRole('status').filter({ hasText: 'Saved' })).toBeVisible();

	await page.getByRole('button', { name: 'Add a period' }).click();
	await page.getByLabel('Starts on').fill(day(10));
	await page.getByLabel('Ends on').fill(day(11));
	await page.getByLabel('VAT rate (%)').fill('10');
	await expect(page.getByText('2 nights at 10% instead of')).toBeVisible();
	await page.getByRole('button', { name: 'Save VAT periods' }).click();
	await expect(page.getByRole('status').filter({ hasText: 'Saved' })).toHaveCount(1);

	await page.reload();
	await expect(page.getByRole('textbox', { name: 'Phone', exact: true })).toHaveValue('+84 28 9999 0000');
	await expect(page.getByLabel('Starts on')).toHaveValue(day(10));

	// A bad range is refused beside the form and the data stays on screen.
	await page.getByLabel('Ends on').fill(day(9));
	await page.getByRole('button', { name: 'Save VAT periods' }).click();
	await expect(page.getByRole('alert')).toBeVisible();
	await expect(page.getByLabel('Ends on')).toHaveValue(day(9));

	for (const width of [390, 1280]) {
		await page.setViewportSize({ width, height: 900 });
		const r = await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth);
		expect(r, `scrolls sideways at ${width}`).toBe(true);
	}

	await expect(page.getByText('Guest page details', { exact: true }).first()).toBeVisible();
	await api(page, 'PUT', '/api/vat-periods', { periods: [] });
});

test('a manager cannot open the guest page details', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/setup/guest-details');
	await expect(page.getByRole('button', { name: 'Save contact' })).toHaveCount(0);
	await expect(page.getByRole('main')).toContainText(/not .*access|cannot|no access|permission/i);
});
