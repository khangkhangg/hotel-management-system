import { expect, test } from '@playwright/test';
import { addDays, hotelToday, loginAs } from './auto-helpers';

const SHOTS = process.env.PANEL_SHOTS;

// The status word takes a line of its own on a phone, so names and amounts keep the width.
for (const width of [320, 390]) {
	test(`Calendar day list at ${width}: a name is one line and an amount stays with its words`, async ({ page }) => {
		await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
		await page.setViewportSize({ width, height: 844 });
		await loginAs(page, 'lan@hotel.com');
		const today = await hotelToday(page);
		const room = (id: string) => ({ id, number: id, floor: 1, status: 'clean', roomTypeId: 't', roomTypeName: 'Deluxe' });
		const stay = (id: string, guestName: string, status: string, balance: number) => ({ id, reservationId: id, code: id, source: 'direct', total: balance, adults: 2, children: 0, status, guestName, roomId: id, roomTypeId: 't', from: today, to: addDays(today, 1), currency: 'VND', balance });
		const data = { blocks: [], holds: [], stopSells: [], rooms: [room('110'), room('111')], stays: [stay('110', 'Park Ji-woo', 'checked_in', 0), stay('111', 'Sophie Martin', 'confirmed', 11000000)] };
		await page.route('**/api/calendar?*', (r) => r.fulfill({ json: data }));
		await page.goto('/calendar');
		const names = page.locator('.day .name');
		await expect(names).toHaveCount(2, { timeout: 15000 });
		if (SHOTS) await page.screenshot({ path: `${SHOTS}/daylist-vi-${width}.png`, fullPage: true });
		for (const n of await names.all()) expect(await n.evaluate((e) => e.getClientRects()[0].height / parseFloat(getComputedStyle(e).lineHeight)), await n.innerText()).toBeLessThan(1.5);
		const owed = page.locator('.day .owed');
		expect(await owed.evaluate((e) => e.getClientRects().length), 'the amount and its words share one line').toBe(1);
		expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
	});
}
