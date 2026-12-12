import { expect, test, type Page } from '@playwright/test';
import { loginAs } from './auto-helpers';
import { stayFromToday } from './journey-checks';

const out = process.env.W42_OUT;
const shot = async (page: Page, name: string) => {
	if (out) await page.screenshot({ path: `${out}/${name}.png` });
};

// The script's tall leading is for Urdu running text. On the big hotel name it splits the lines apart.
test('the Urdu hero keeps the hotel name together', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto('/book/main-hotel?lang=ur&preview=1&theme=elegant');
	const h1 = page.locator('h1').first();
	await expect(h1).toBeVisible();
	await page.waitForLoadState('networkidle');
	await shot(page, 'hero-ur');
	const ratio = await h1.evaluate((e) => parseFloat(getComputedStyle(e).lineHeight) / parseFloat(getComputedStyle(e).fontSize));
	expect(ratio).toBeLessThanOrEqual(1.6);
});

/** Every tab sits inside the tab box, and the box ends above what follows it. */
async function tabsStayInside(page: Page) {
	const list = page.getByRole('dialog').locator('.segmented').filter({ hasText: 'Ghi chú' });
	const box = await list.evaluate((el) => {
		const r = el.getBoundingClientRect();
		const next = el.nextElementSibling!.getBoundingClientRect();
		const tabs = [...el.children].map((c) => c.getBoundingClientRect());
		return { top: r.top, bottom: r.bottom, left: r.left, right: r.right, next: next.top, tabs: tabs.map((b) => ({ top: b.top, bottom: b.bottom, left: b.left, right: b.right })) };
	});
	for (const b of box.tabs) {
		expect(b.top).toBeGreaterThanOrEqual(box.top);
		expect(b.bottom).toBeLessThanOrEqual(box.bottom);
		expect(b.left).toBeGreaterThanOrEqual(box.left);
		expect(b.right).toBeLessThanOrEqual(box.right);
	}
	expect(box.next).toBeGreaterThanOrEqual(box.bottom);
}

for (const start of [390, 1280]) {
	test(`stay panel tabs stay in their box at 390, opened at ${start}`, async ({ page }) => {
		await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
		await page.setViewportSize({ width: start, height: 844 });
		await loginAs(page, 'mai@hotel.com');
		const stay = await stayFromToday(page, `Tabs ${start}`, 2);
		await page.goto(`/today?reservation=${stay}`);
		await expect(page.getByRole('dialog').locator('.segmented').filter({ hasText: 'Ghi chú' })).toBeVisible();
		await page.setViewportSize({ width: 390, height: 844 });
		await page.waitForTimeout(800);
		await shot(page, `tabs-from-${start}`);
		await tabsStayInside(page);
		await page.setViewportSize({ width: 320, height: 700 });
		await page.waitForTimeout(500);
		await shot(page, `tabs-320-from-${start}`);
		await tabsStayInside(page);
	});
}
