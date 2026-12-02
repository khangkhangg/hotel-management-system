import { expect, test } from '@playwright/test';
import { tickPolicies } from './auto-helpers.ts';

const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);

test('the booking carries the tags from the link the guest arrived by', async ({ page }) => {
	await page.goto('/book/main-hotel?utm_source=facebook&utm_campaign=december&utm_medium=books');
	await page.waitForLoadState('networkidle'); // the page is drawn on the server first
	await page.getByLabel('Arrival').fill(day(20));
	await page.getByLabel('Departure').fill(day(22));
	await page.getByRole('button', { name: 'Show rooms' }).click();
	await page.getByRole('button', { name: 'Select room' }).first().click();
	await page.getByLabel('Full name').fill('Tag Tester');
	await page.getByLabel('Email').fill('tags@example.com');
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();

	const posted = page.waitForRequest((r) => r.method() === 'POST' && r.url().endsWith('/bookings'));
	await tickPolicies(page);
	await page.getByRole('button', { name: 'Confirm booking' }).click();

	expect((await posted).postDataJSON().attribution).toEqual({
		source: 'facebook',
		medium: 'books',
		campaign: 'december'
	});
});
