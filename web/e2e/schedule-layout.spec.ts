import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers.ts';

for (const width of [1280, 744]) {
	test(`every shift time is readable in Vietnamese at ${width}`, async ({ page }) => {
		await loginAs(page, 'owner@hotel.com');
		// Added to the answer, not saved, so the publish test keeps its empty week.
		await page.route('**/api/schedule/week*', async (route) => {
			const week = await (await route.fetch()).json();
			week.people.push({ userId: 'x', name: 'Lan Vo', team: 'front_desk', kind: 'part', label: 'Part time', maxWeekMinutes: 2880, weekMinutes: 480, atLimit: false, freeDays: [] });
			week.shifts.push({ id: 's', userId: 'x', day: week.days[1], start: 840, end: 1320, team: 'front_desk' });
			await route.fulfill({ json: week });
		});
		await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/team/schedule');
		const time = page.locator('.grid.week .shift .time').first();
		await expect(time).toBeVisible({ timeout: 20000 });
		const cut = await page.locator('.grid.week .shift .time').evaluateAll((els) => els.filter((e) => e.scrollWidth > e.clientWidth).map((e) => e.textContent));
		expect(cut).toEqual([]);
		await expect(page.locator('main')).not.toContainText('Part time');
		await page.screenshot({ path: `${process.env.SHOTS ?? 'test-results'}/schedule-after-${width}.png`, fullPage: true });
	});
}
