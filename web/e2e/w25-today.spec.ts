import { expect, test } from '@playwright/test';
import { api, loginAs } from './auto-helpers';

const out = process.env.W25_OUT;
const tops = (els: Element[]) => [...new Set(els.map((e) => Math.round(e.getBoundingClientRect().top)))];

test('the owner chart keeps its dates on one line at every width', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	for (const width of [390, 744, 1024, 1280]) {
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/today');
		const days = page.locator('.bars li .day:not(.lastyear)');
		await expect(days).toHaveCount(14);
		expect(await days.evaluateAll(tops), `${width}`).toHaveLength(width < 640 ? 2 : 1);
		if (out) await page.screenshot({ path: `${out}/owner-${width}.png`, fullPage: true });
	}
});

test('front desk buttons keep their words on one line and alerts keep Dismiss beside Snooze', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	const type = (await api<{ id: string; name: string }[]>(page, 'GET', '/api/room-types')).body.find((t) => t.name === 'Deluxe')!;
	const plan = (await api<{ id: string; roomTypeId: string }[]>(page, 'GET', '/api/rate-plans')).body.find((p) => p.roomTypeId === type.id)!;
	const today = await page.evaluate(() => new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Ho_Chi_Minh' }).format(new Date()));
	const to = new Date(Date.parse(today) + 864e5).toISOString().slice(0, 10);
	await api(page, 'POST', '/api/reservations', { guest: { name: 'Group Guest Widebutton', email: 'wide@example.com', phone: '+84 90 000 0000' }, rooms: [{ roomTypeId: type.id, ratePlanId: plan.id, from: today, to, adults: 1, children: 0 }] });
	await page.context().clearCookies();
	await loginAs(page, 'lan@hotel.com');
	await page.route('**/api/alerts', (route) =>
		route.fulfill({ json: [1, 2].map((n) => ({ id: `a${n}`, checkKind: `x${n}`, severity: 'info', openedAt: new Date().toISOString(), reason: { text: `Guest ${n} has not arrived by 22:00 and has not paid.` }, targetRole: 'front_desk', action: { kind: 'do', label: 'Mark as no-show', changes: [] } })) })
	);
	for (const width of [744, 1280, 390]) {
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/today');
		await page.waitForLoadState('networkidle');
		const buttons = page.locator('.row-actions .button');
		await expect(buttons.first()).toBeVisible();
		if (width >= 640) expect(await buttons.evaluateAll((els) => els.filter((e) => e.getBoundingClientRect().height > 52).map((e) => e.textContent)), `${width}: wrapped buttons`).toEqual([]);
		expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth), `${width}: sideways scroll`).toBeLessThanOrEqual(0);
		const row = page.locator('.panel li .row').first();
		const [snooze, dismiss] = await Promise.all(['Snooze 3 hours', 'Dismiss'].map((name) => row.getByRole('button', { name }).boundingBox()));
		expect(dismiss!.y, `${width}: Dismiss beside Snooze`).toBe(snooze!.y);
		if (out) await page.screenshot({ path: `${out}/desk-${width}.png`, fullPage: true });
	}
});
