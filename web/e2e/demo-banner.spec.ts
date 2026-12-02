import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers';

const banner = 'Demo hotel: data resets every night';

test('a demo session shows the reset banner in the staff app', async ({ page }) => {
	await page.route('**/api/demo/status', (route) => route.fulfill({ json: { demo: true } }));
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/');
	await expect(page.getByRole('status').filter({ hasText: banner })).toBeVisible();
});

test('a real session shows no banner', async ({ page }) => {
	await page.route('**/api/demo/status', (route) => route.fulfill({ json: { demo: false } }));
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/');
	await expect(page.getByRole('navigation', { name: 'Main', exact: true })).toBeVisible();
	await expect(page.getByText(banner)).toHaveCount(0);
});

test('without demo mode the status address is missing and no banner shows', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/');
	await expect(page.getByRole('navigation', { name: 'Main', exact: true })).toBeVisible();
	await expect(page.getByText(banner)).toHaveCount(0);
});
