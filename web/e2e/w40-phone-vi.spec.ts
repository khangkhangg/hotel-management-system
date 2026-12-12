import { expect, test, type Locator } from '@playwright/test';
import { loginAs } from './auto-helpers.ts';

// Vietnamese on a phone: long money, long names and short choices stay inside their boxes.
const SHOTS = process.env.PANEL_SHOTS;
test.use({ viewport: { width: 390, height: 844 } });
test.beforeEach(async ({ page }) => {
	await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
	await loginAs(page, 'owner@hotel.com');
});
const box = async (l: Locator) => (await l.boundingBox())!;
const shot = async (l: Locator, name: string) => { if (SHOTS) await l.page().screenshot({ path: `${SHOTS}/${name}-vi-390.png`, fullPage: true }); };

test('a long amount stays inside its Overview card', async ({ page }) => {
	await page.goto('/');
	const tile = page.locator('.tile', { hasText: 'Đã thu tháng này' });
	await expect(tile.locator('.value')).toContainText('₫');
	await tile.locator('.value').evaluate((v) => { const f = v.querySelector<HTMLElement>('.figure') ?? (v as HTMLElement); f.style.setProperty('--chars', '12'); f.textContent = '34.396.375 ₫'; });
	const range = await tile.locator('.value').evaluate((v) => { const r = document.createRange(); r.selectNodeContents(v); return r.getBoundingClientRect().right; });
	const card = await box(tile);
	expect(range).toBeLessThanOrEqual(card.x + card.width - 8);
	await shot(tile, 'overview');
});

test('three long room type names share one row', async ({ page }) => {
	// The sample hotel has two short names, so the grid answer gets the live demo's three.
	await page.route('**/api/price-grid*', async (route) => {
		const res = await route.fetch();
		const rows = (await res.json()) as { roomType: string; ratePlanId: string }[];
		const names: Record<string, string> = { Deluxe: 'Deluxe River View', Suite: 'Riverside Suite' };
		const long = rows.map((r) => ({ ...r, roomType: names[r.roomType] ?? r.roomType }));
		await route.fulfill({ response: res, json: [...long, { ...long[0], roomType: 'Standard City View', ratePlanId: 'x' }] });
	});
	await page.goto('/prices/rates');
	const group = page.locator('.control .segmented');
	await expect(group.locator('button')).toHaveCount(3);
	const tops = await group.locator('button').evaluateAll((els) => els.map((e) => Math.round(e.getBoundingClientRect().y)));
	expect(new Set(tops).size).toBe(1);
	await shot(group, 'rates');
});

test('the food period switch gives its words room', async ({ page }) => {
	await page.goto('/setup/food');
	const chosen = page.locator('.segmented', { hasText: 'Tuần' }).locator('button', { hasText: 'Tháng' });
	await expect(chosen).toBeVisible();
	expect(await chosen.evaluate((b) => parseFloat(getComputedStyle(b).paddingInlineStart))).toBeGreaterThanOrEqual(12);
	await shot(chosen, 'food');
});

test('the cash float intro is whole', async ({ page }) => {
	await page.goto('/setup/cash-float');
	await expect(page.locator('.page-header .note')).toBeVisible();
	await page.waitForTimeout(300);
	await expect(page.locator('.page-header .more')).toHaveCount(0);
	await shot(page.locator('.page-header'), 'cashfloat');
});

test('a meter row keeps its name and button on one line, with the price under them', async ({ page }) => {
	await page.goto('/setup/long-stay');
	const row = page.locator('tr', { hasText: 'Điện' }).first();
	const [name, button, price] = [await box(row.locator('td').nth(0)), await box(row.getByRole('button')), await box(row.locator('td').nth(1))];
	expect(Math.abs(button.y + button.height / 2 - (name.y + name.height / 2))).toBeLessThanOrEqual(3);
	if (SHOTS) await row.screenshot({ path: `${SHOTS}/meter-row-vi-390.png` });
	expect(price.y).toBeGreaterThanOrEqual(button.y + button.height - 1);
	await expect(page.getByText('Hóa đơn chưa trả và hư hỏng')).toBeVisible();
	await shot(row, 'longstay');
});
