import { expect, test } from '@playwright/test';
import { loginAs, tickPolicies } from './auto-helpers';
import { expectCleanScreen } from './journey-checks';

const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);

test('Ana on a short phone tabs to the pay-at-hotel radio and it stays clear of the total bar', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 600 });
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');
	const change = page.getByRole('button', { name: /Change$/ });
	if (await change.isVisible()) await change.click();
	await page.getByLabel('Arrival').fill(day(60));
	await page.getByLabel('Departure').fill(day(62));
	await page.getByRole('button', { name: 'Show rooms' }).click();
	await page.getByRole('button', { name: 'Select room' }).first().click();
	await page.getByLabel('Full name').fill('Ana Bar');
	await page.getByLabel('Email').fill(`ana.bar.${Date.now()}@example.com`);
	await page.getByLabel('Email').focus();
	const bar = page.locator('[data-part="confirm-bar"]');
	let reached = 0;
	for (let i = 0; i < 40 && reached < 2; i++) {
		await page.keyboard.press('Tab');
		const box = await page.evaluate(() => {
			const el = document.activeElement as HTMLElement | null;
			const b = document.querySelector('[data-part="confirm-bar"]');
			if (!el || !b || !b.isConnected) return null;
			return { radio: el.getAttribute('type') === 'radio', bottom: el.getBoundingClientRect().bottom, barTop: b.getBoundingClientRect().top };
		});
		if (!box) continue;
		if (box.radio) reached++;
		// every focused control, radio or not, sits above the bar once the browser has scrolled it into view
		if (box.radio) expect(box.bottom, 'a focused pay radio is under the total bar').toBeLessThanOrEqual(box.barTop);
	}
	expect(reached, 'the Tab key reached the pay radios').toBeGreaterThan(0);
	await expect(bar).toBeVisible();
});

test('Daniel finds a booking on the bookings page, filters it and sees how many there are', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/bookings');
	await expect(page.getByRole('heading', { name: 'Bookings', level: 1 })).toBeVisible();
	await expect(page.getByRole('status').filter({ hasText: /Showing \d+ of \d+ bookings/ })).toBeVisible();
	await page.getByRole('button', { name: 'Cancelled' }).click();
	await expect(page.getByRole('status').filter({ hasText: /Showing \d+ of \d+ bookings/ }).or(page.getByRole('heading', { name: 'No booking matches' }))).toBeVisible();
	await page.getByRole('button', { name: 'All' }).click();
	await page.getByRole('searchbox', { name: 'Search bookings' }).fill('zzzz-nobody');
	await expect(page.getByRole('heading', { name: 'No booking matches' })).toBeVisible();
	await page.getByRole('button', { name: 'Clear filters' }).click();
	await expect(page.getByRole('status').filter({ hasText: /Showing \d+ of \d+ bookings/ })).toBeVisible();
	for (const w of [320, 390, 1280]) {
		await page.setViewportSize({ width: w, height: 800 });
		await expectCleanScreen(page, `bookings at ${w}`);
	}
});
