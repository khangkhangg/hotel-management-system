import { expect, test } from '@playwright/test';
import { addDays, api, hotelToday, loginAs } from './auto-helpers';
import { expectCleanScreen, stayFromToday } from './journey-checks';

for (const [width, height] of [[390, 844], [1280, 800]]) {
	test(`front desk finds tomorrow's order and opens it at ${width}`, async ({ page }) => {
		await page.setViewportSize({ width, height });
		await loginAs(page, 'lan@hotel.com');
		const guest = `Meal Guest ${width}`;
		const stay = await stayFromToday(page, guest, 2);
		const packages = (await api<{ id: string; name: string }[]>(page, 'GET', '/api/meals/packages')).body;
		const lunch = packages.find((p) => p.name === 'Lunch set')!;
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
		await expect(panel.getByText('On the bill.', { exact: false })).toBeVisible();
	});
}
