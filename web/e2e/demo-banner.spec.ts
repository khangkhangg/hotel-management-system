import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers';

const banner = 'Demo hotel: data resets every night';

test('a demo session shows a small Demo chip whose tooltip tells about the nightly reset', async ({ page }) => {
	await page.route('**/api/demo/status', (route) => route.fulfill({ json: { demo: true } }));
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/');
	const chip = page.locator('.topbar').getByText('Demo', { exact: true });
	await expect(chip).toBeVisible();
	await chip.hover();
	await expect(page.getByText(banner)).toBeVisible();
});

test('a real session shows no banner', async ({ page }) => {
	await page.route('**/api/demo/status', (route) => route.fulfill({ json: { demo: false } }));
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/');
	await expect(page.getByRole('navigation', { name: 'Main', exact: true })).toBeVisible();
	await expect(page.locator('.topbar').getByText('Demo', { exact: true })).toHaveCount(0);
});

test('without demo mode the status address says no and no banner shows', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/');
	await expect(page.getByRole('navigation', { name: 'Main', exact: true })).toBeVisible();
	await expect(page.locator('.topbar').getByText('Demo', { exact: true })).toHaveCount(0);
});
