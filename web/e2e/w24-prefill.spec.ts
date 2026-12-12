import { expect, test } from '@playwright/test';
import { selectRoom, tickPolicies, pickStay } from './auto-helpers';

const day = (n: number) => new Date(Date.now() + n * 86400000).toISOString().slice(0, 10);

test('the confirmation fills the code and email on the manage page, and asks for the link as before', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');
	await pickStay(page, day(10), day(12));
	await selectRoom(page);
	await page.getByLabel('Full name').fill('Lena Fischer');
	await page.getByLabel('Email').fill('lena@example.com');
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
	await tickPolicies(page);
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	await expect(page.getByRole('heading', { name: 'Your booking is confirmed' })).toBeVisible();
	await expect(page.getByText(/Includes VAT/)).toBeVisible();
	await page.getByRole('link', { name: 'Manage a booking' }).last().click();
	await expect(page.getByLabel('Email')).toHaveValue('lena@example.com');
	await expect(page.getByLabel('Booking code')).not.toHaveValue('');
	await expect(page.getByRole('button', { name: 'Send me the link' })).toBeEnabled();
});
