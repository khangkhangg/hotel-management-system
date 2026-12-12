import { expect, test } from '@playwright/test';
import { addDays, book, hotelToday } from './auto-helpers';

// Longer words than the English ones must not be cut in a choice, or push the arrivals table off the screen.
test('a narrow choice keeps each word whole instead of cutting it', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.setViewportSize({ width: 744, height: 900 });
	await page.goto('/money/reports');
	const track = page.locator('.control .segmented').nth(1);
	await expect(track).toBeVisible();
	const cut = await track.evaluate((el: HTMLElement) => {
		el.style.inlineSize = '200px';
		const buttons = [...el.querySelectorAll('button')];
		for (const b of buttons) {
			b.textContent = 'Buchungsseite';
			b.style.whiteSpace = 'nowrap';
		}
		return buttons.filter((b) => b.scrollWidth > b.clientWidth).length;
	});
	expect(cut).toBe(0);
});

for (const width of [320, 390, 744, 1280]) {
	test(`the front desk arrivals table stays on the screen with long Vietnamese words at ${width}`, async ({ page }) => {
		await page.request.get('/api/test/login?email=lan@hotel.com');
		await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/today');
		const rows = page.locator('.today-list tbody tr');
		await expect(rows.first()).toBeVisible();
		await rows.first().evaluate((tr) => {
			const name = tr.querySelector('td button, td a');
			if (name) name.textContent = 'Pay Automatic Nguyễn Hoàng Anh Thư 390';
			for (const b of tr.querySelectorAll('.button')) b.textContent = 'Nhận thanh toán 1.200.000 ₫ và nhận phòng';
		});
		const past = await page.evaluate(() => [...document.querySelectorAll('.today-list table, .today-list .button')].filter((e) => e.getBoundingClientRect().right > innerWidth + 1).map((e) => `${e.tagName} ${e.className} ${Math.round(e.getBoundingClientRect().width)} ${(e.closest('.today-list')?.getAttribute('aria-label') ?? '')} ${(e.textContent ?? '').trim().slice(0, 30)} ws=${getComputedStyle(e).whiteSpace} td=${e.closest('td') ? getComputedStyle(e.closest('td')!).whiteSpace : ''}`));
		expect(past).toEqual([]);
	});
}

test('a long guest name waiting for a room wraps inside the calendar at 320', async ({ page }) => {
	await page.request.get('/api/test/login?email=lan@hotel.com');
	const today = await hotelToday(page);
	await book(page, 'Nguyễn Hoàng Anh Thư Phương Linh', today, addDays(today, 1));
	await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
	await page.setViewportSize({ width: 320, height: 900 });
	await page.goto('/calendar');
	await expect(page.locator('.tray li').first()).toBeVisible();
	expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)).toBeLessThanOrEqual(0);
});
