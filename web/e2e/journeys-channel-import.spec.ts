import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers.ts';

test.use({ reducedMotion: 'reduce' });

test('a manager links a booking-site calendar to one room, on phone and desktop, right to left', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/setup/channels');
	const section = page.getByRole('heading', { name: 'Calendars from booking sites' });
	await expect(section).toBeVisible();

	const choose = page.getByLabel('Link to');
	const room = (await choose.locator('option').allTextContents()).find((o) => o.startsWith('Room '));
	expect(room, 'the demo hotel has rooms to pick').toBeTruthy();
	await choose.selectOption({ label: room! });
	await page.getByLabel('Name', { exact: true }).fill('Airbnb with a very long name that goes on and on and on and on and on');
	await page.getByLabel('Calendar link (https)').fill('https://calendar.example.invalid/a-very-long-path/room.ics');
	await page.getByRole('button', { name: 'Add calendar' }).click();
	await expect(page.getByText(room!, { exact: true }).first()).toBeVisible({ timeout: 30_000 });

	for (const [width, height, dir] of [[390, 844, 'ltr'], [1280, 900, 'ltr'], [390, 844, 'rtl']] as const) {
		await page.setViewportSize({ width, height });
		await page.evaluate((d) => (document.documentElement.dir = d), dir);
		const fits = await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth);
		expect(fits, `${width} ${dir} fits`).toBe(true);
		expect((await new AxeBuilder({ page }).analyze()).violations, `${width} ${dir} axe`).toEqual([]);
	}
	await page.evaluate(() => (document.documentElement.dir = 'ltr'));
	await page.getByRole('button', { name: 'Remove' }).first().click();
});

test('a role without access to channels cannot open the calendars', async ({ page }) => {
	await loginAs(page, 'nobody@hotel.com');
	const res = await page.request.get('/api/channel/ical-imports');
	expect(res.status()).toBe(403);
});
