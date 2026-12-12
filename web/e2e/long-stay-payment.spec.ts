import { expect, test } from '@playwright/test';
import { addDays, api, hotelToday, loginAs } from './auto-helpers';
import { expectCleanScreen } from './journey-checks';

const shots = process.env.R9_DIR;

// Front desk takes a month's payment from the stay panel in 2 clicks (Money tab, Take payment): the amount is the sent month,
// then the guest's own page shows the bill as paid.
for (const [width, height] of [[390, 844], [744, 1133]]) {
	test(`the front desk takes a month's payment in 2 clicks at ${width}`, async ({ page }) => {
		await page.setViewportSize({ width, height });
		await loginAs(page, 'mai@hotel.com');
		const types = (await api<{ id: string }[]>(page, 'GET', '/api/room-types')).body;
		const plan = await api<{ ratePlanId: string }>(page, 'PUT', '/api/long-stay-plans/new', {
			roomTypeId: types[0].id, name: `Monthly pay ${width}`, model: 'all_in', monthlyRent: 140000, deposit: 0, depositMonths: 1,
			cleaningFee: 0, cleanEveryDays: 7, cleanVisitPrice: 0, dueDays: 0, includes: ''
		});
		expect(plan.status).toBe(201);
		const from = await hotelToday(page); // month 1 is due the day the stay starts
		const email = `pay${width}@example.com`;
		const booked = await api<{ id: string }>(page, 'POST', '/api/reservations', {
			guest: { name: `Pay ${width}`, email, phone: '+84 90 000 0000' },
			rooms: [{ roomTypeId: types[0].id, ratePlanId: plan.body.ratePlanId, from, to: addDays(from, 90), adults: 1, children: 0 }]
		});
		expect(booked.status).toBe(201);

		// The statement job sends each month's bill; only a sent month is due now.
		const folio = await api<{ longStay: { periods: { id: string }[] } }>(page, 'GET', `/api/reservations/${booked.body.id}/folio`);
		expect((await api(page, 'POST', `/api/billing-periods/${folio.body.longStay.periods[0].id}/statement`, {})).status).toBe(204);

		await loginAs(page, 'lan@hotel.com');
		await page.goto(`/calendar?reservation=${booked.body.id}`);
		const panel = page.getByRole('dialog').first();
		await panel.getByRole('button', { name: 'Money', exact: true }).click();
		// The sent month is the amount already in the field; the deposit above it is its own ledger.
		await expect(panel.getByRole('textbox', { name: 'Amount' }).last()).toHaveValue('140,000');
		if (shots) await page.screenshot({ path: `${shots}/pay-form-${width}.png` });
		await panel.getByRole('button', { name: 'Take payment' }).click();
		await expect(page.getByText('Payment recorded')).toBeVisible();
		await expectCleanScreen(page, `month payment at ${width}`);
		if (shots) await page.screenshot({ path: `${shots}/pay-done-${width}.png` });

		// The guest's own bills page now shows the month as paid.
		await page.goto(await (await page.request.get(`/api/test/last-link?email=${email}`)).text());
		await expect(page.getByRole('heading', { name: 'Your bills' })).toBeVisible();
		await expect(page.getByText('Paid').first()).toBeVisible();
		await expectCleanScreen(page, `guest bills at ${width}`);
		if (shots) await page.screenshot({ path: `${shots}/guest-bills-${width}.png` });
	});
}
