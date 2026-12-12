import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers.ts';

test.describe.configure({ mode: 'serial' });
test.beforeAll(async ({ request }) => {
	expect((await request.get('/api/test/history')).status()).toBe(204);
});
test.afterAll(async ({ request }) => {
	expect((await request.get('/api/test/history?clear=1')).status()).toBe(204);
});

for (const width of [390, 744, 1280]) {
	test(`a Vietnamese revenue report reads cleanly at ${width}`, async ({ page }) => {
		await loginAs(page, 'rita@hotel.com');
		await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
		// The engine writes suggestion titles with ISO dates.
		await page.route('**/api/forecast', async (route) => {
			const body = await (await route.fetch()).json();
			body.changes = [{ title: 'Deluxe River View (Flexible), 2026-12-26', kind: 'price', effect: 936000, href: '/prices/suggestions' }];
			await route.fulfill({ json: body });
		});
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/money/reports');
		await expect(page.getByRole('heading', { name: 'Báo cáo', level: 1 })).toBeVisible();
		await expect(page.getByText('Deluxe River View').first()).toBeVisible();
		const words = await page.locator('main').innerText();
		expect(words).not.toMatch(/\d{4}-\d{2}-\d{2}|\b(Mon|Tue|Wed|Thu|Fri|Sat|Sun), /);
		expect(words).not.toMatch(/\d\.\d(%| điểm)/);
		const why = page.locator('.answer').last();
		const edge = async (part: string) => (await why.locator(part).first().boundingBox())!.x;
		expect(Math.abs((await edge('.button')) - (await edge('p')))).toBeLessThanOrEqual(1);
		const chart = page.getByRole('group', { name: 'Xu hướng' });
		await chart.scrollIntoViewIfNeeded();
		const clashes = await chart.evaluate((svg) => {
			const boxes = [...svg.querySelectorAll(':scope > text')].map((e) => ({ s: e.textContent, r: e.getBoundingClientRect() }));
			const card = svg.closest('section')!.getBoundingClientRect();
			return boxes.flatMap((a, i) => [
				...(a.r.left < card.left || a.r.right > card.right ? [`${a.s} leaves the card`] : []),
				...boxes.slice(i + 1).filter((b) => a.r.left < b.r.right - 1 && b.r.left < a.r.right - 1 && a.r.top < b.r.bottom - 1 && b.r.top < a.r.bottom - 1).map((b) => `${a.s} / ${b.s}`)
			]);
		});
		expect(clashes).toEqual([]);
		expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)).toBeLessThanOrEqual(0);
		await page.screenshot({ path: `${process.env.SHOTS ?? 'test-results'}/reports-vi-${width}.png`, fullPage: true });
	});
}
