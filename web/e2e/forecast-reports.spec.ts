import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers.ts';

// The hotel has 24 months of stays that ended for these tests, and gives them back after.
test.describe.configure({ mode: 'serial' });
test.beforeAll(async ({ request }) => {
	expect((await request.get('/api/test/history')).status()).toBe(204);
});
test.afterAll(async ({ request }) => {
	expect((await request.get('/api/test/history?clear=1')).status()).toBe(204);
});

test('the owner reads the answers, the numbers, the forecast and what to change', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/money/reports');
	await expect(page.getByRole('heading', { name: 'Reports', level: 1 })).toBeVisible();
	await expect(page.getByRole('heading', { name: 'Ahead of last year?' })).toBeVisible();
	await expect(page.getByRole('heading', { name: 'On track for the forecast?' })).toBeVisible();
	await expect(page.getByRole('heading', { name: 'The one thing to do' })).toBeVisible();
	for (const tile of ['Room revenue', 'Occupancy', 'Average price per room sold (ADR)', 'Room revenue per room you have (RevPAR)']) {
		await expect(page.getByRole('button', { name: new RegExp('^' + tile.replace(/[()]/g, '.')) }).first()).toBeVisible();
	}

	// the trend: a point says its number, and the forecast covers the next 3 months
	await expect(page.getByRole('group', { name: 'Trend' }).getByRole('button')).not.toHaveCount(0);
	await page.getByRole('group', { name: 'Trend' }).getByRole('button', { name: /forecast/ }).first().click();
	await expect(page.getByText(/forecast: .*likely .* to /)).toBeVisible();
	await expect(page.getByText(/The forecast was within 6% of the real number in \d+ of the last \d+ months\./)).toBeVisible();
	await page.getByRole('button', { name: 'Occupancy', exact: true }).last().click();
	await expect(page.getByText(/%$/).first()).toBeVisible();

	// next 3 months
	const next = page.getByRole('table', { name: 'Next 3 months' });
	await expect(next.getByRole('row')).toHaveCount(4);

	// a tile opens the parts
	await page.getByRole('button', { name: /^Room revenue/ }).first().click();
	await expect(page.getByRole('dialog').getByText('Rooms', { exact: true })).toBeVisible();
	await page.keyboard.press('Escape');

	// the period changes the step of the chart: weeks have no forecast
	await page.getByRole('button', { name: 'Week', exact: true }).click();
	await expect(page.getByText(/Only weeks that happened are shown/)).toBeVisible();
	await page.getByRole('button', { name: 'Day', exact: true }).click();
	await expect(page.getByText('Last year', { exact: true }).first()).toBeVisible();

	// the record exports stay
	await expect(page.getByRole('button', { name: 'Download CSV' })).toBeVisible();
});

test('revenue sees the reports without the record exports', async ({ page }) => {
	await loginAs(page, 'rita@hotel.com');
	await page.goto('/money/reports');
	await expect(page.getByRole('heading', { name: 'Ahead of last year?' })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Download CSV' })).toHaveCount(0);
});

test('front desk cannot open the reports', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/money/reports');
	await expect(page.getByRole('heading', { name: 'Ahead of last year?' })).toHaveCount(0);
});

for (const width of [375, 744, 1280]) {
	test(`the reports have no sideways scroll and no axe violations at ${width}`, async ({ page }) => {
		await loginAs(page, 'owner@hotel.com');
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/money/reports');
		await expect(page.getByRole('heading', { name: 'Ahead of last year?' })).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
		await page.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running')); // axe reads colours mid-fade otherwise
		const results = await new AxeBuilder({ page }).analyze();
		expect(results.violations.map((v) => `${v.id}: ${v.nodes.length}`)).toEqual([]);
	});
}
