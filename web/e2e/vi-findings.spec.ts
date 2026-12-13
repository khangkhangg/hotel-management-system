import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers.ts';

const shots = process.env.SHOTS ?? 'test-results';
const screens: [string, string, RegExp?][] = [
	['orders', '/meals/orders'],
	['plans', '/prices/plans', /Không hủy miễn phí/],
	['overview', '/'],
	['risk', '/risk', /booking_com|acme_travel|Imported guest/],
	['team', '/team'],
	['channels', '/setup/channels', /channel manager/i],
	['profit', '/money/profit', /Room cost for|Fixed costs|Staff hours|Pay rate for|\d{4}-\d{2}\b/],
	['statements', '/money/statements', /tháng Tháng/],
	// the kiosk holds the session, so it comes last
	['kiosk', '/kiosk', /Nhóm lễ tân/]
];

for (const width of [1280, 390]) {
	test(`Vietnamese owner screens at ${width}`, async ({ page }) => {
		await loginAs(page, 'owner@hotel.com');
		await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
		await page.setViewportSize({ width, height: 900 });
		for (const [name, path, never] of screens) {
			await page.goto(path);
			await expect(page.locator('main :is(h1, h2)').first(), name).toBeVisible();
			await page.waitForLoadState('networkidle');
			if (never) expect.soft(await page.locator('main').innerText(), name).not.toMatch(never);
			expect.soft(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth), `${name} sideways`).toBeLessThanOrEqual(0);
			if (name === 'orders' && width === 1280) {
				const middles = await page.locator('main .bar > *').evaluateAll((els) => els.map((e) => Math.round((e.getBoundingClientRect().top + e.getBoundingClientRect().bottom) / 2)));
				expect.soft(Math.max(...middles) - Math.min(...middles), `filters on one row: ${middles}`).toBeLessThanOrEqual(2);
			}
			await page.screenshot({ path: `${shots}/find-${name}-${width}.png`, fullPage: true });
		}
	});
}
