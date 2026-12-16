import { expect, test, type Page } from '@playwright/test';
import { addDays, api, hotelToday, loginAs } from './auto-helpers';
import { expectCleanScreen } from './journey-checks';

const shots = process.env.R9_DIR;

// The kitchen's booked list says how many portions are expected to be eaten. The rate comes from counted closes,
// so a spec writes them straight into the throwaway database (the test hook), and it is 100% before 4 closes.
// Books 2 guests for 2 nights from tomorrow with an included breakfast of one dish, and returns the dish and the first date.
async function bookBreakfast(page: Page, width: number) {
	const dish = await api<{ id: string }>(page, 'POST', '/api/meals/dishes', { name: `Eggs ${width}`, allergensRecorded: true, allergens: [] });
	expect(dish.status).toBe(201);
	const plan = `Breakfast included ${width}`;
	const pack = await api<{ id: string }>(page, 'POST', '/api/meals/packages', {
		name: `Breakfast ${width}`, category: 'breakfast', priceModel: 'order', price: 800, active: true, mealSlot: 'breakfast',
		parts: [{ dishId: dish.body.id, quantity: 1, day: 'chosen', choice: 1, isDefault: true, priceShare: 100 }]
	});
	expect(pack.status).toBe(201);
	const types = (await api<{ id: string }[]>(page, 'GET', '/api/room-types')).body;
	const ratePlan = await api<{ id: string }>(page, 'POST', '/api/rate-plans', { roomTypeId: types[0].id, name: plan, mealPlan: plan });
	expect(ratePlan.status).toBe(201);
	const today = await hotelToday(page);
	const from = addDays(today, 1);
	expect((await api(page, 'PUT', '/api/rates', { ratePlanId: ratePlan.body.id, from: today, to: addDays(today, 30), price: 9000 })).status).toBe(200);
	expect((await api(page, 'PUT', '/api/meals/plan-packages', { links: [{ mealPlan: plan, packageId: pack.body.id, dishId: dish.body.id }] })).status).toBe(204);
	const booked = await api(page, 'POST', '/api/reservations', {
		guest: { name: `Forecast ${width}`, email: `forecast${width}@example.com`, phone: '+84 90 000 0000' },
		rooms: [{ roomTypeId: types[0].id, ratePlanId: ratePlan.body.id, from, to: addDays(from, 2), adults: 2, children: 0 }]
	});
	expect(booked.status).toBe(201);

	return { dish, from };
}

for (const [width, height] of [[390, 844], [744, 1133]]) {
	test(`the booked list at ${width} expects fewer portions once 4 meals are counted`, async ({ page }) => {
		await page.setViewportSize({ width, height });
		await loginAs(page, 'mai@hotel.com');
		const { dish, from } = await bookBreakfast(page, width);
		await page.goto('/meals');
		const open = async () => {
			await page.getByRole('button', { name: 'Booked portions' }).click();
			return page.getByRole('dialog', { name: 'Booked portions' });
		};
		let panel = await open();
		let days = panel.locator('p.row', { hasText: `Eggs ${width}` });
		await expect(days).toHaveCount(2);
		await expect(panel.getByText('Early', { exact: true }).first()).toBeVisible(); // 3 days ahead
		for (const i of [0, 1]) await expect(days.nth(i)).not.toContainText('Expect');

		// 4 counted breakfasts where 5 of 10 included portions were eaten: half of the 2 booked
		const morning = addDays(from, 1);
		const made = await api(page, 'GET', `/api/test/counted-closes?date=${morning}&slot=breakfast&dish=${dish.body.id}&n=4&included=10&eaten=5`);
		expect(made.status).toBe(204);
		await page.reload();
		panel = await open();
		days = panel.locator('p.row', { hasText: `Eggs ${width}` });
		await expect(days.nth(0)).toContainText('Expect 1 eaten');
		await expect(days.nth(1)).not.toContainText('Expect');
		await expectCleanScreen(page, `booked list at ${width}`);
		if (shots) await page.screenshot({ path: `${shots}/booked-${width}.png` });
	});
}

for (const [width, height] of [[390, 844], [744, 1133]]) {
	test(`the owner saves the forecast settings at ${width}`, async ({ page }) => {
		await page.setViewportSize({ width, height });
		await loginAs(page, 'mai@hotel.com');
		await page.goto('/meals');
		await page.getByRole('button', { name: 'Meal times', exact: true }).click();
		const panel = page.getByRole('dialog', { name: 'Meal times' });
		const forecast = panel.getByRole('group', { name: 'Forecast' });
		await forecast.scrollIntoViewIfNeeded();
		await forecast.getByLabel('Expected to eat, %').fill('80');
		await forecast.getByLabel('Spare margin, %').fill('10');
		await forecast.getByText('Add the usual walk-ins to the booked list').click();
		if (shots) await page.screenshot({ path: `${shots}/forecast-settings-${width}.png` });
		await panel.getByRole('button', { name: 'Save meal times' }).click();
		await expect(panel).toBeHidden();
		await page.getByRole('button', { name: 'Meal times', exact: true }).click();
		await expect(page.getByRole('dialog', { name: 'Meal times' }).getByLabel('Spare margin, %')).toHaveValue('10');
		await expectCleanScreen(page, `forecast settings at ${width}`);
	});
}

// The usual walk-ins are the average of the same weekday over the last 8 weeks, and the screen says so.
for (const [width, height] of [[390, 844], [1280, 800]]) {
	test(`the booked list says what the usual walk-ins rest on at ${width}`, async ({ page }) => {
		await page.setViewportSize({ width, height });
		await loginAs(page, 'mai@hotel.com');
		const { dish, from } = await bookBreakfast(page, width);
		expect((await api(page, 'PUT', '/api/meals/settings', { forecastWalkIns: true })).status).toBe(204);
		const morning = addDays(from, 1);
		expect((await api(page, 'GET', `/api/test/counted-closes?date=${morning}&slot=breakfast&dish=${dish.body.id}&n=3&eaten=5&walkIns=6`)).status).toBe(204);
		await page.goto('/meals');
		await page.getByRole('button', { name: 'Booked portions' }).click();
		const panel = page.getByRole('dialog', { name: 'Booked portions' });
		await expect(panel.getByText('Usually 6 walk-ins').first()).toBeVisible();
		await expect(panel.getByText(/^Based on the last 3 \w+s$/).first()).toBeVisible();
		await expectCleanScreen(page, `usual walk-ins at ${width}`);
	});
}
