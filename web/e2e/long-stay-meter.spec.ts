import { expect, test } from '@playwright/test';
import { addDays, api, hotelToday, loginAs } from './auto-helpers';
import { expectCleanScreen } from './journey-checks';

const shots = process.env.R9_DIR;

// A housekeeper reads the electricity and water meter of a long stay room on a phone, and the next read shows the use.
for (const [width, height] of [[390, 844], [744, 1133]]) {
	test(`a housekeeper reads a room's meters at ${width}`, async ({ page }) => {
		await page.setViewportSize({ width, height });
		await loginAs(page, 'mai@hotel.com');
		const types = (await api<{ id: string }[]>(page, 'GET', '/api/room-types')).body;
		const room = await api<{ id: string }>(page, 'POST', '/api/rooms', { roomTypeId: types[0].id, number: `M${width}`, floor: 2 });
		expect(room.status).toBe(201);
		const plan = await api<{ ratePlanId: string }>(page, 'PUT', '/api/long-stay-plans/new', {
			roomTypeId: types[0].id, name: `Meter plan ${width}`, model: 'mini_apartment', monthlyRent: 140000, deposit: 0, depositMonths: 1,
			cleaningFee: 0, cleanEveryDays: 7, cleanVisitPrice: 0, dueDays: 0, includes: ''
		});
		expect(plan.status).toBe(201);
		const from = await hotelToday(page);
		const booked = await api<{ id: string }>(page, 'POST', '/api/reservations', {
			guest: { name: `Meter ${width}`, email: `meter${width}@example.com`, phone: '+84 90 000 0000' },
			rooms: [{ roomTypeId: types[0].id, ratePlanId: plan.body.ratePlanId, from, to: addDays(from, 60), adults: 1, children: 0 }]
		});
		expect(booked.status).toBe(201);
		expect((await api(page, 'POST', `/api/reservations/${booked.body.id}/assign`, { roomId: room.body.id })).status).toBe(204);
		expect((await api(page, 'POST', `/api/reservations/${booked.body.id}/meters/ask`, {})).status).toBe(204);

		await loginAs(page, 'tuan@hotel.com');
		await page.goto('/rooms');
		await page.getByRole('button', { name: new RegExp(`^Read meters? ?M${width}`) }).or(page.getByRole('button', { name: `Read M${width}` })).first().click();
		const panel = page.getByRole('dialog').first();
		const fields = panel.getByRole('textbox');
		await fields.nth(0).fill('1200');
		await fields.nth(1).fill('35');
		const save = panel.getByRole('button', { name: 'Save reading' });
		await expect(save).toBeEnabled();
		if (shots) await page.screenshot({ path: `${shots}/meter-now-${width}.png` });
		// Taken at once, with no wait: an enabled button shows its full colour, not a fade from the disabled one.
		expect(await save.evaluate((b) => b.getAnimations().length)).toBe(0);
		expect(await save.evaluate((b) => getComputedStyle(b).backgroundColor)).toBe(await page.evaluate(() => { const d = document.createElement('div'); d.style.color = 'var(--color-action)'; document.body.append(d); const c = getComputedStyle(d).color; d.remove(); return c; }));
		await save.click();
		await expect(page.getByText(/saved/i).first()).toBeVisible();
		await expectCleanScreen(page, `meter read at ${width}`);
		if (shots) await page.screenshot({ path: `${shots}/meter-saved-${width}.png` });
	});
}
