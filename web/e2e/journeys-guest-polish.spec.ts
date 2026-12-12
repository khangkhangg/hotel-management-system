import { expect, test } from '@playwright/test';
import { selectRoom } from './auto-helpers.ts';

// Live run 3 findings on the guest booking page, one test.
test('the guest form flags a bad phone, counts text and keeps a long request inside the page', async ({ page }) => {
	test.setTimeout(120_000);
	await page.request.get('/api/test/clear-limits');
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');

	// An unknown promo code is named next to the field; adults stop at what the largest room sleeps.
	await page.getByRole('button', { name: /^(Arrive|Change)/ }).first().click();
	const sheet = page.getByRole('dialog');
	for (let i = 0; i < 3; i++) await sheet.getByRole('button', { name: 'More Adults' }).click(); // 2 to 5
	await expect(page.getByText('The largest room sleeps 4 guests').first()).toBeVisible();
	for (let i = 0; i < 2; i++) await sheet.getByRole('button', { name: 'Fewer Adults' }).click();
	await sheet.getByLabel('Promo code').fill('NOSUCHCODE');
	await sheet.getByRole('button', { name: 'Show rooms' }).click();
	await expect(page.getByText('That code is not valid').first()).toBeVisible();

	await selectRoom(page);
	await page.getByLabel('Phone').fill('12');
	await page.getByLabel('Phone').blur();
	await expect(page.getByText('Enter a phone number with 7 to 15 digits')).toBeVisible();
	await page.getByLabel('Phone').fill('+84 912 345 678');

	const long = 'x'.repeat(1000);
	await page.getByLabel('Special requests (optional)').fill(long);
	await expect(page.getByText('1000 of 1000')).toBeVisible();
	await page.getByLabel('Full name').fill('Long Text');
	await page.getByLabel('Email').fill('long.text@example.com');
	await page.getByRole('radio', { name: /Bank transfer/ }).check();
	const ack = page.getByLabel(/read the hotel policies/);
	if (await ack.count()) await ack.check({ force: true });
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	await expect(page.locator('[data-part="confirmation"]')).toContainText('x'.repeat(50));
	expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)).toBeLessThanOrEqual(0);
});
