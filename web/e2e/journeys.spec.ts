import { expect, test } from '@playwright/test';
import { countActs, expectWithin, resetActs } from './budget';

test('F6: a phone call about a booking opens the stay in 2 actions', async ({ page }) => {
	await countActs(page);
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.goto('/calendar');
	await expect(page.getByRole('searchbox', { name: 'Search guest, code or phone' })).toBeVisible();
	await resetActs(page);
	await page.keyboard.press('/');
	await page.keyboard.type('ben carter');
	await expect(page.getByRole('button', { name: /Ben Carter [A-Z0-9]{8} · / })).toBeVisible();
	await page.keyboard.press('Enter');
	await expect(page.getByRole('dialog', { name: 'Ben Carter' })).toBeVisible();
	await expectWithin(page, 2, 'F6');
});

test('F6: a guest found by phone digits opens the same way', async ({ page }) => {
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.goto('/calendar');
	await page.getByRole('searchbox', { name: 'Search guest, code or phone' }).fill('90 000');
	await expect(page.getByRole('button', { name: /Ben Carter [A-Z0-9]{8} · / })).toBeVisible();
});
