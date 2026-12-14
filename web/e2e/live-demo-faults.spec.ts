// Layout faults found on the live demo, checked rendered at desktop and phone widths.
import { expect, test } from '@playwright/test';
import { api, loginAs } from './auto-helpers';

const out = process.env.SHOTS_OUT ?? '';
const day = (n: number) => new Date(Date.now() + n * 86400000).toISOString().slice(0, 10);
const guest = (nights: number, more = '') => `/book/main-hotel?preview=1&theme=elegant&checkin=${day(10)}&checkout=${day(10 + nights)}${more}`;

for (const width of [1280, 390]) {
	test(`${width}: the over 30 nights refusal is on screen after Show rooms, lined up with the date bar`, async ({ page }) => {
		await page.setViewportSize({ width, height: 800 });
		await page.goto(guest(40));
		await page.waitForLoadState('networkidle');
		await page.locator('[data-part="stay"] .primary').click();
		const refusal = page.getByText(/Online stays go up to 30 nights/);
		await expect(refusal).toBeVisible();
		await page.waitForTimeout(2500); // the scroll keeps correcting for up to 2 seconds
		if (out) await page.screenshot({ path: `${out}/refusal-${width}.png` });
		await expect(refusal).toBeInViewport({ ratio: 1 });
		const bar = (await page.locator('[data-part="stay"] .lines').boundingBox())!;
		const text = (await refusal.boundingBox())!;
		if (width === 1280) expect(Math.abs(text.x - bar.x)).toBeLessThan(2);
		else await expect(page.locator('[data-part="reserve"]')).not.toContainText('Choose dates');
	});

	test(`${width}: the folded nights line has an arrow and the Arabic date arrow points onward`, async ({ page }) => {
		await page.setViewportSize({ width, height: 800 });
		await page.goto(guest(9, '&lang=ar'));
		await page.waitForLoadState('networkidle');
		await page.locator('[data-part="stay"] .primary').click();
		if (out) await page.screenshot({ path: `${out}/rooms-ar-${width}.png`, fullPage: true });
		const details = page.locator('[data-part="rate"] details.nights').first();
		await details.locator('> summary').click();
		await expect(details.locator('details[data-part="nights"]')).toBeVisible();
		await page.locator('[data-part="rate"] .buy button').first().click();
		const summary = page.locator('[data-part="summary"]');
		await expect(summary).toContainText('←');
		await expect(summary).not.toContainText('→');
		if (width === 390) {
			// a phone folds the stay, then the price details
			await summary.locator('details[data-part="fold"] > summary').click();
			await summary.locator('details:has(details[data-part="nights"]) > summary').last().click();
		}
		const nights = summary.locator('details[data-part="nights"] > summary');
		if (out) await page.screenshot({ path: `${out}/summary-ar-${width}.png`, fullPage: true });
		expect(await nights.evaluate((el) => getComputedStyle(el, '::after').content)).not.toBe('none');
	});
}

test('390: a Revenue Today price card shows both Now and Suggested', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await loginAs(page, 'rita@hotel.com');
	const sug = { id: 'a', title: `Standard City View (Flexible), ${day(1)}`, level: 'safe', confidence: 'high', status: 'open', change: { from: 10000, to: 10500 }, risk: 'safe', reason: [], expectedEffect: 500, state: 'open' };
	await page.route('**/api/suggestions', (route) => route.fulfill({ json: [sug] }));
	await page.goto('/today');
	const block = page.locator('[data-block="prices"]');
	await expect(block.locator('tbody tr')).toHaveCount(1);
	await block.scrollIntoViewIfNeeded();
	if (out) await page.screenshot({ path: `${out}/revenue-390.png`, fullPage: true });
	for (const label of ['Now', 'Suggested']) await expect(block.locator(`td[data-label="${label}"]`)).toBeInViewport({ ratio: 1 });
	for (const label of ['Now', 'Suggested'])
		expect(await block.locator(`td[data-label="${label}"]`).evaluate((td) => {
			const r = td.getBoundingClientRect();
			return td.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2));
		}), `${label} is covered or hidden`).toBe(true);
});

test('1280: the extras table has apart price headers and no sideways scroll', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 800 });
	await loginAs(page, 'owner@hotel.com');
	const ids: string[] = [];
	const run = Date.now() % 100000; // names are unique, so a rerun on the same server still adds its own
	for (const name of [`Saigon Tours ${run}`, `Parity Site ${run}`])
		ids.push((await api<{ id: string }>(page, 'POST', '/api/sales-channels', { name, kind: 'tour_agency', priceRuleKind: 'percent', priceRuleValue: 0, commissionBp: 1200, active: true })).body.id);
	const extra = { name: `Airport pickup by private car ${run}`, kind: 'service', unit: 'each', price: 35000000, cost: 20000000, costSet: true, channelPrices: ids.map((channelId) => ({ channelId, sold: true, price: 32000000 })) };
	expect((await api(page, 'POST', '/api/extras', extra)).status).toBe(201);
	await page.goto('/extras');
	await page.waitForLoadState('networkidle');
	if (out) await page.screenshot({ path: `${out}/extras-1280.png`, fullPage: true });
	const table = page.locator('table').first();
	await expect(table).toBeVisible();
	const gap = await table.evaluate((t) => {
		const box = (i: number) => {
			const range = document.createRange();
			range.selectNodeContents(t.querySelectorAll('th')[i]);
			return range.getBoundingClientRect();
		};
		return box(2).left - box(1).right;
	});
	const over = await table.evaluate((t) => t.parentElement!.scrollWidth - t.parentElement!.clientWidth);
	expect({ gap: gap >= 16, over }).toEqual({ gap: true, over: 0 });
});

test('390: a Suggestions price card shows both Now and Suggested', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await loginAs(page, 'rita@hotel.com');
	const sug = { id: 'a', title: `Standard City View (Flexible), ${day(1)}`, level: 'safe', confidence: 'high', status: 'open', change: { from: 10000, to: 10500 }, risk: 'safe', reason: [], expectedEffect: 500, state: 'open' };
	await page.route('**/api/suggestions', (route) => route.fulfill({ json: [sug] }));
	await page.goto('/prices/suggestions');
	for (const label of ['Now', 'Suggested']) await expect(page.locator(`td[data-label="${label}"]`)).toBeVisible();
});
