import { expect, test } from '@playwright/test';
import { tickPolicies } from './auto-helpers.ts';

const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);

test('the owner adds an extra and the front desk puts it on a stay', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.goto('/extras');
	await page.getByRole('button', { name: 'Add extra' }).click();
	await page.getByLabel('Name', { exact: true }).fill('Airport pickup');
	await page.getByLabel('Price', { exact: true }).fill('25');
	await page.getByLabel('Cost to you').fill('15');
	await expect(page.getByText('Margin 40%')).toBeVisible();
	await page.getByRole('dialog').getByRole('button', { name: 'Add extra' }).click();
	await expect(page.getByRole('button', { name: 'Airport pickup' })).toBeVisible();

	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle'); // the page is drawn on the server first, so wait until it is live before typing
	await page.getByLabel('Arrival').fill(day(10));
	await page.getByLabel('Departure').fill(day(12));
	await page.getByRole('button', { name: 'Show rooms' }).click();
	await page.getByRole('button', { name: 'Select room' }).first().click();
	await page.getByRole('checkbox', { name: /Airport pickup/ }).check();
	await expect(page.getByRole('listitem').filter({ hasText: 'Airport pickup' })).toBeVisible();
	await page.getByLabel('Full name').fill('Eva Lindqvist');
	await page.getByLabel('Email').fill('eva@example.com');
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
	await tickPolicies(page);
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	await expect(page.getByRole('heading', { name: 'Your booking is confirmed' })).toBeVisible();

	await page.request.get('/api/test/login?email=daniel@hotel.com');
	await page.goto('/calendar');
	await page.getByRole('button', { name: /Eva Lindqvist/ }).first().click();
	await page.getByRole('button', { name: 'Money', exact: true }).click();
	await page.getByLabel('How many').fill('2');
	await page.getByRole('button', { name: 'Add to the stay' }).click();
	await expect(page.getByText('Extra added to the stay.')).toBeVisible();
	await expect(page.getByRole('cell', { name: 'Airport pickup × 2' })).toBeVisible();
});
