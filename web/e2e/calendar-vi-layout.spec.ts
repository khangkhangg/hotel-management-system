import { expect, test } from '@playwright/test';
import { api, loginAs } from './auto-helpers';

const SHOTS = process.env.PANEL_SHOTS;

// Vietnamese words are longer: the day heads and a room's state must stay on one line each, not break into pieces.
test('the calendar in Vietnamese keeps day heads and room state on single lines at 1280', async ({ page }) => {
	await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
	await page.setViewportSize({ width: 1280, height: 900 });
	await loginAs(page, 'mai@hotel.com');
	const rooms = (await api<{ id: string; status: string }[]>(page, 'GET', '/api/rooms')).body;
	const room = rooms.find((r) => r.status === 'clean')!;
	expect((await api(page, 'PATCH', `/api/rooms/${room.id}/status`, { status: 'inspect' })).status).toBe(204);
	try {
		await page.goto('/calendar');
		const days = page.locator('.head .day');
		await days.first().waitFor();
		await page.waitForTimeout(1200);
		if (SHOTS) await page.screenshot({ path: `${SHOTS}/calendar-vi-1280.png` });
		for (const d of await days.all()) {
			const lines = await d.evaluate((el) => [...el.children].map((c) => Math.round(c.getBoundingClientRect().height / parseFloat(getComputedStyle(c).lineHeight))));
			expect(lines, 'weekday and date are one line each').toEqual([1, 1]);
		}
		const state = page.locator('small.dirty').first();
		const h = await state.evaluate((el) => [el.getBoundingClientRect().height, parseFloat(getComputedStyle(el).lineHeight)]);
		expect(h[0], 'the room state is one line').toBeLessThanOrEqual(h[1] + 1);
	} finally {
		await api(page, 'PATCH', `/api/rooms/${room.id}/status`, { status: 'clean' });
	}
});
