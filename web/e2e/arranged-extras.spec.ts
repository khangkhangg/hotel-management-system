import { expect, test } from '@playwright/test';
import { addDays, api, book, hotelToday, openTrayBooking } from './auto-helpers.ts';

test('an extra the hotel arranges waits in the Inbox, the desk confirms it with a pick-up time, and the booking panel shows the answer', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	const today = await hotelToday(page);
	const extra = await api<{ id: string }>(page, 'POST', '/api/extras', { name: 'Hoi An tour e2e', kind: 'tour', unit: 'per_person', price: 900000, needsArranging: true });
	expect(extra.status).toBe(201);
	const guest = 'Arranged Guest';
	const res = await book(page, guest, addDays(today, 3), addDays(today, 4));
	expect((await api(page, 'POST', `/api/reservations/${res}/extras`, { extraId: extra.body.id, quantity: 2 })).status).toBe(201);

	await page.goto('/inbox/services');
	const row = page.getByRole('listitem').filter({ hasText: 'Hoi An tour e2e' });
	await expect(row).toBeVisible();
	await row.getByLabel('Pick-up time (optional)').fill('08:30');
	await row.getByRole('button', { name: 'Confirm', exact: true }).click();
	await expect(page.getByText('Confirmed. The guest is told.')).toBeVisible();

	await page.goto('/calendar');
	await openTrayBooking(page, new RegExp(guest));
	await expect(page.getByRole('listitem').filter({ hasText: 'Hoi An tour e2e' }).filter({ hasText: 'Confirmed 08:30' })).toBeVisible();
});

test('the owner marks an extra as arranged by the hotel and links it to breakfast on the Extras page', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	const made = await api<{ id: string }>(page, 'POST', '/api/extras', { name: 'Buffet e2e', kind: 'service', unit: 'per_person_night', price: 120000 });
	expect(made.status).toBe(201);
	await api(page, 'POST', '/api/meals/dishes', { name: 'Eggs e2e', allergensRecorded: true, allergens: [] });
	await page.goto('/extras');
	await page.getByRole('button', { name: 'Buffet e2e' }).click();
	await page.getByText('The hotel arranges this', { exact: true }).click();
	await page.getByLabel('Meal slot').selectOption('breakfast');
	await page.getByLabel('Dish').selectOption({ label: 'Eggs e2e' });
	await page.getByRole('button', { name: /^Save/ }).click();
	await expect(page.getByRole('dialog')).toBeHidden();
	const rows = (await api<{ id: string; needsArranging: boolean; mealSlot: string; mealDishId: string | null }[]>(page, 'GET', '/api/extras?all=1')).body;
	const row = rows.find((x) => x.id === made.body.id)!;
	expect(row).toMatchObject({ needsArranging: true, mealSlot: 'breakfast' });
	expect(row.mealDishId).toBeTruthy();
});
