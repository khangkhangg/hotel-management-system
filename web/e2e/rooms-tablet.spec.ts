import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers.ts';

const shots = process.env.SHOTS ?? 'test-results';
test.use({ serviceWorkers: 'block' }); // or the offline worker answers before the fixtures
const task = (n: string) => ({ id: `k${n}`, roomId: `r${n}`, roomNumber: n, floor: 1, roomType: 'Deluxe River View', kind: 'stayover', status: 'todo', roomStatus: 'clean', assignedTo: null, arrivalToday: false, departureToday: false, startedAt: null, usualMinutes: 0, requests: '', occupied: true, leavesBy: '12:00', sentBack: null });

for (const width of [744, 390]) {
	test(`Vietnamese rooms list at ${width}`, async ({ page }) => {
		await loginAs(page, 'owner@hotel.com');
		await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
		await page.route(/\/api\/rooms$/, (r) => r.fulfill({ json: ['101', '110'].map((n) => ({ id: `r${n}`, number: n, floor: 1, status: n === '101' ? 'dirty' : 'clean', roomTypeId: 't' })) }));
		await page.route(/\/api\/room-types$/, (r) => r.fulfill({ json: [{ id: 't', name: 'Deluxe River View', baseGuests: 2, maxGuests: 3 }] }));
		await page.route(/\/api\/housekeeping\/tasks\?/, (r) => r.fulfill({ json: [{ ...task('110'), arrivalToday: true, assignedTo: 'h1' }] }));
		await page.route(/\/api\/colleagues/, (r) => r.fulfill({ json: [{ id: 'h1', name: 'Tuan Le', role: 'housekeeping' }] }));
		await page.setViewportSize({ width, height: 1000 });
		await page.goto('/rooms');
		const note = page.getByText('Dọn phòng khách ở lại').locator('visible=true');
		await expect(note).toBeVisible({ timeout: 30_000 }); // the dev server builds the page on first visit
		expect(await note.evaluate((e) => e.getClientRects().length === 1 && e.getBoundingClientRect().height < 2 * parseFloat(getComputedStyle(e).lineHeight))).toBe(true);
		if (width >= 640) expect(await note.evaluate((e) => getComputedStyle(e).display)).toBe('block'); // not run on after the room type
		await expect(page.getByText('Giao cho Tuan Le').locator('visible=true')).toBeVisible(); // who has the room
		await page.screenshot({ path: `${shots}/rooms-vi-${width}.png`, fullPage: true });
		if (width < 640) return;
		// the row's button and its More menu share one line
		for (const cell of await page.locator('.wide .actions').all()) {
			const middles = await cell.locator('button:visible').evaluateAll((els) => els.map((e) => Math.round(e.getBoundingClientRect().top + e.getBoundingClientRect().height / 2)));
			expect(middles.length).toBe(2);
			expect(Math.abs(middles[0] - middles[1])).toBeLessThanOrEqual(2);
		}
	});
}
