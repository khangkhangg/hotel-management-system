import { test } from '@playwright/test';
import { loginAs } from './auto-helpers';

// Screenshot capture for the r9 review. Skipped unless R9_DIR is set.
const dir = process.env.R9_DIR;
const pages: [string, string, string][] = [
	['lan@hotel.com', '/today', 'fd-today'],
	['lan@hotel.com', '/issues', 'fd-issues'],
	['lan@hotel.com', '/guests', 'fd-guests'],
	['lan@hotel.com', '/calendar', 'fd-calendar'],
	['lan@hotel.com', '/inbox', 'fd-inbox'],
	['lan@hotel.com', '/rooms', 'fd-rooms'],
	['tuan@hotel.com', '/today', 'hk-today'],
	['mai@hotel.com', '/today', 'mgr-today'],
	['mai@hotel.com', '/meals', 'mgr-meals'],
	['mai@hotel.com', '/team', 'mgr-team'],
	['owner@hotel.com', '/today', 'owner-today'],
	['owner@hotel.com', '/setup', 'owner-setup'],
	['owner@hotel.com', '/money/statements', 'owner-statements'],
	['owner@hotel.com', '/overview', 'owner-overview']
];
test.skip(!dir, 'set R9_DIR to capture');
for (const [email, path, name] of pages)
	for (const w of [390, 744])
		test(`shot ${name} ${w}`, async ({ page }) => {
			await page.setViewportSize({ width: w, height: 900 });
			await loginAs(page, email);
			await page.goto(path);
			await page.waitForLoadState('networkidle');
			await page.waitForTimeout(600);
			await page.screenshot({ path: `${dir}/${process.env.R9_TAG ?? 'before'}-${name}-${w}.png`, fullPage: true });
		});
