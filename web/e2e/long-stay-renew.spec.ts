import { expect, test } from '@playwright/test';
import { addDays, api, hotelToday, loginAs } from './auto-helpers';
import { expectCleanScreen } from './journey-checks';

const shots = process.env.R9_DIR;

// A manager changes the rent of the months of a long stay that are not sent yet: see the cost, then confirm.
for (const [width, height] of [[390, 844], [744, 1133]]) {
	test(`the manager changes a long stay's rent from the third month at ${width}`, async ({ page }) => {
		await page.setViewportSize({ width, height });
		await loginAs(page, 'mai@hotel.com');
		const types = (await api<{ id: string }[]>(page, 'GET', '/api/room-types')).body;
		const plan = await api<{ ratePlanId: string }>(page, 'PUT', '/api/long-stay-plans/new', {
			roomTypeId: types[0].id, name: `Monthly ${width}`, model: 'all_in', monthlyRent: 140000, deposit: 0, depositMonths: 1,
			cleaningFee: 0, cleanEveryDays: 7, cleanVisitPrice: 0, dueDays: 0, includes: ''
		});
		expect(plan.status).toBe(201);
		const from = addDays(await hotelToday(page), 1);
		const booked = await api<{ id: string }>(page, 'POST', '/api/reservations', {
			guest: { name: `Renew ${width}`, email: `renew${width}@example.com`, phone: '+84 90 000 0000' },
			rooms: [{ roomTypeId: types[0].id, ratePlanId: plan.body.ratePlanId, from, to: addDays(from, 120), adults: 1, children: 0 }]
		});
		expect(booked.status).toBe(201);

		await page.goto(`/calendar?reservation=${booked.body.id}`);
		const panel = page.getByRole('dialog').first();
		const section = panel.getByRole('heading', { name: 'Change the rent' });
		await section.scrollIntoViewIfNeeded();
		await panel.getByLabel('From month').selectOption({ index: 2 });
		await panel.getByLabel('New rent per month').fill('200000');
		await panel.getByRole('button', { name: 'See the cost' }).click();
		await expect(panel.getByText(/Stay total .* instead of /)).toBeVisible();
		await section.scrollIntoViewIfNeeded();
		if (shots) await page.screenshot({ path: `${shots}/renew-${width}.png` });
		await panel.getByRole('button', { name: 'Change rent' }).click();
		await page.getByRole('dialog', { name: /Change the rent from/ }).getByRole('button', { name: 'Change rent' }).click();
		await expect(page.getByText(/Rent changed from/)).toBeVisible();
		const folio = await api<{ longStay: { periods: { total: number }[] } }>(page, 'GET', `/api/reservations/${booked.body.id}/folio`);
		expect(folio.body.longStay.periods.map((p) => p.total)).toEqual([140000, 140000, 200000, 200000]);
		await expectCleanScreen(page, `renew rent at ${width}`);
	});
}
