import { expect, test } from '@playwright/test';
import { loginAs, pickStay, selectRoom, tickPolicies } from './auto-helpers';

const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);
const noScroll = (page: import('@playwright/test').Page) => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth);

// The throwaway e2e hotel stands in for the Riverside demo: the live server is not touched.
for (const width of [390, 1280]) {
	test(`the owner sets a deposit and the guest is told how much to send, at ${width}px`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await loginAs(page, 'owner@hotel.com');
		await page.goto('/booking-site');
		const bank = page.locator('li.type', { has: page.getByRole('heading', { name: /Bank transfer/ }) });
		await bank.getByLabel('Deposit to send now').fill('30');
		await bank.getByRole('button', { name: 'Save' }).click();
		await expect(bank.getByText('Saved')).toBeVisible();
		expect(await noScroll(page)).toBe(true);

		await page.goto('/book/main-hotel');
		await page.waitForLoadState('networkidle');
		await pickStay(page, day(20), day(22));
		await selectRoom(page);
		await page.getByLabel('Full name').fill('Mai Tran');
		await page.getByLabel('Email').fill(`mai${width}@example.com`);
		await page.getByRole('radio', { name: /Bank transfer/ }).check();
		await tickPolicies(page);
		await page.getByRole('button', { name: 'Confirm booking' }).click();
		await expect(page.getByText(/Send .+ now to keep your room\./)).toBeVisible();
		await expect(page.getByText(/The other .+ is paid at the hotel\./)).toBeVisible();
		expect(await noScroll(page)).toBe(true);

		await page.goto('/booking-site'); // put the hotel back to the whole bill for the next specs
		await bank.getByLabel('Deposit to send now').fill('0');
		await bank.getByRole('button', { name: 'Save' }).click();
		await expect(bank.getByText('Saved')).toBeVisible();
	});
}
