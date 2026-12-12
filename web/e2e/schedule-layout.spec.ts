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
			const day = week.days[3];
			Object.assign(week.cover[day].housekeeping, { status: 'leave', ifApprovedMinutes: 480, needMinutes: 960 });
			week.fixes = [{ kind: 'leave', day, team: 'housekeeping', start: 420, end: 900, minutes: 480 }];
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
		const lines = await page.locator('.grid.week button.cover.leave .words').first().evaluate((e) => e.getBoundingClientRect().height / parseFloat(getComputedStyle(e).lineHeight));
		expect(Math.round(lines), 'lines in the leave cell').toBeLessThanOrEqual(width === 744 ? 4 : 3); // a 744 column is 72 px
	});
}
