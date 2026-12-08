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
