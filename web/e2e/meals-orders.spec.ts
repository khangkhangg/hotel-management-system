import { expect, test, type Page } from '@playwright/test';
import { addDays, api, hotelToday, loginAs } from './auto-helpers';
import { expectCleanScreen, stayFromToday } from './journey-checks';

// The test hotel has no meals (only HOTEL_DEMO=1 seeds them), so the manager adds this one.
async function lunchSet(page: Page): Promise<{ id: string }> {
	await loginAs(page, 'mai@hotel.com');
	const found = (await api<{ id: string; name: string }[]>(page, 'GET', '/api/meals/packages')).body.find((p) => p.name === 'Lunch set');
	if (found) return found;
	const dish = await api<{ id: string }>(page, 'POST', '/api/meals/dishes', { name: 'Chicken rice', allergensRecorded: true, allergens: [] });
	expect(dish.status).toBe(201);
	const made = await api<{ id: string }>(page, 'POST', '/api/meals/packages', {
		name: 'Lunch set', category: 'lunch', priceModel: 'order', price: 1200, active: true, mealSlot: 'lunch',
		parts: [{ dishId: dish.body.id, quantity: 1, day: 'chosen', priceShare: 100 }]
	});
	expect(made.status).toBe(201);
	return made.body;
}

for (const [width, height] of [[390, 844], [1280, 800]]) {
	test(`front desk finds tomorrow's order and opens it at ${width}`, async ({ page }) => {
		await page.setViewportSize({ width, height });
		const lunch = await lunchSet(page);
		await loginAs(page, 'lan@hotel.com');
		const guest = `Meal Guest ${width}`;
		const stay = await stayFromToday(page, guest, 2);
		const made = await api(page, 'POST', `/api/reservations/${stay}/meals`, {
			packageId: lunch.id, slot: 'lunch', dates: [addDays(await hotelToday(page), 1)], portions: 2
		});
		expect(made.status).toBe(201);

		await page.goto('/meals/orders');
		await page.getByRole('button', { name: 'Tomorrow', exact: true }).click();
		await page.getByRole('searchbox', { name: 'Search room, guest or dish' }).fill(guest);
		await expect(page.getByRole('heading', { name: /^Lunch, / })).toBeVisible();
		await expect(page.getByText('Chicken rice 2')).toBeVisible();
		await expectCleanScreen(page, `meal orders at ${width}`);

		await page.getByRole('button', { name: 'No room', exact: true }).click();
		const panel = page.getByRole('dialog', { name: `No room, ${guest}` });
		await expect(panel.getByRole('link', { name: 'Open stay' })).toBeVisible();
		await panel.getByRole('button', { name: 'Cancel Chicken rice' }).click();
		const confirm = page.getByRole('dialog', { name: 'Cancel Chicken rice' });
		await expect(confirm.getByText('The kitchen will no longer count it, and its charge comes off the bill.')).toBeVisible();
		await confirm.getByRole('button', { name: 'Keep order' }).click();
		await expect(confirm).toBeHidden();
	});
}
