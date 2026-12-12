import { expect, test, type Locator } from '@playwright/test';
import { loginAs } from './auto-helpers.ts';

const shots = 'C:/Users/khang/AppData/Local/Temp/claude/063c9199d13b48d5/82418471-5a99-4b44-bb48-1e3e6993db43/scratchpad/r9';
test.use({ viewport: { width: 390, height: 844 } });
test.describe.configure({ mode: 'serial' });

test.beforeAll(async ({ request }) => {
	expect((await request.get('/api/test/history')).status()).toBe(204);
});
test.afterAll(async ({ request }) => {
	expect((await request.get('/api/test/history?clear=1')).status()).toBe(204);
});

const boxes = async (l: Locator) => (await l.evaluateAll((els) => els.map((e) => { const r = e.getBoundingClientRect(); return { x: r.x, y: r.y, w: r.width, h: r.height, text: e.textContent }; })));

test('Reports: the five period choices share one row and the month names on the chart never touch', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/money/reports');
	await expect(page.getByRole('heading', { name: 'Reports', level: 1 })).toBeVisible();
	const row = await boxes(page.locator('.segmented', { hasText: 'Quarter' }).locator('button'));
	expect(row.length).toBe(5);
	expect(new Set(row.map((b) => Math.round(b.y))).size).toBe(1);
	await expect(page.getByRole('group', { name: 'Trend' })).toBeVisible();
	const all = (await boxes(page.locator('svg text.small:not(.axis)'))).filter((b) => b.w > 0);
	const bottom = Math.max(...all.map((b) => b.y));
	const labels = all.filter((b) => Math.abs(b.y - bottom) < 2).sort((a, b) => a.x - b.x); // the month row, not the Today marker above it
	expect(labels.length).toBeGreaterThan(1);
	for (let i = 1; i < labels.length; i++) expect(labels[i].x, `${labels[i - 1].text} / ${labels[i].text}`).toBeGreaterThanOrEqual(labels[i - 1].x + labels[i - 1].w);
	await page.waitForTimeout(500);
	await page.screenshot({ path: `${shots}/reports-390.png`, fullPage: true });
});

test('Housekeeping: no bottom tab label is cut off', async ({ page }) => {
	await loginAs(page, 'tuan@hotel.com');
	await page.goto('/rooms');
	await expect(page.locator('nav.bottom')).toBeVisible();
	const cut = await page.locator('nav.bottom span:last-child').evaluateAll((els) => els.filter((e) => e.scrollWidth > e.clientWidth + 1).map((e) => e.textContent));
	expect(cut).toEqual([]);
	await page.waitForTimeout(500);
	await page.screenshot({ path: `${shots}/housekeeping-tabs-390.png` });
	await page.getByRole('button', { name: /^(More|Menu)$/ }).click();
	const head = page.locator('.sheethead');
	await expect(head.getByRole('button', { name: /close/i })).toBeVisible();
	expect((await boxes(head.locator('.hotel')))[0].w).toBeGreaterThan(150); // the name is a line of words, not a column of letters
	await page.screenshot({ path: `${shots}/menu-sheet-390.png` });
});
