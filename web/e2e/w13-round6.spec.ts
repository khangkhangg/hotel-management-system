import { expect, test, type Page } from '@playwright/test';
import { addRoom, pickPlan, api } from './auto-helpers.ts';

test.use({ reducedMotion: 'reduce' });
const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);
async function loginAs(page: Page, email: string) {
	expect((await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`)).status()).toBe(204);
}

test('a group is renamed from its panel and deleted while it has no stays', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/guests/groups');
	await page.getByRole('button', { name: 'New group' }).first().click();
	const form = page.getByRole('dialog', { name: 'New group' });
	await form.getByLabel('Group name').fill('Edit me party');
	await form.getByLabel('Departure').fill(day(3));
	await form.getByRole('button', { name: 'Save group' }).click();
	const panel = page.getByRole('dialog', { name: 'Edit me party' });
	await panel.getByRole('button', { name: 'Edit group' }).click();
	await page.getByRole('dialog', { name: 'Edit group' }).getByLabel('Group name').fill('Renamed party');
	await page.getByRole('button', { name: 'Save changes' }).click();
	await expect(page.getByRole('dialog', { name: 'Renamed party' })).toBeVisible();
	await expect(page.getByRole('dialog', { name: 'Renamed party' }).getByRole('link', { name: 'Book a room for this group' })).toBeVisible();
	await page.getByRole('dialog', { name: 'Renamed party' }).getByRole('button', { name: 'Delete group' }).click();
	await page.getByRole('button', { name: 'Delete this group' }).click();
	await expect(page.getByRole('row', { name: /Renamed party/ })).toHaveCount(0);
	await expect(page.getByRole('dialog', { name: 'Renamed party' })).toBeHidden();
});

test('New booking says a long-stay plan is billed month by month, with the rent', async ({ page }) => {
	await addRoom(); // a room free on all 45 nights
	await loginAs(page, 'mai@hotel.com');
	const types = (await api<{ id: string }[]>(page, 'GET', '/api/room-types')).body;
	const made = await api(page, 'PUT', '/api/long-stay-plans/new', { roomTypeId: types[0].id, name: 'Monthly stay', model: 'all_in', monthlyRent: 1800000, deposit: 0, depositMonths: 1, cleaningFee: 0, cleanEveryDays: 0, cleanVisitPrice: 0, dueDays: 0, includes: '' });
	expect(made.status).toBe(201);
	await page.goto(`/bookings/new?from=${day(10)}&to=${day(55)}`);
	await pickPlan(page, 'Rate plan', 'Monthly stay');
	await expect(page.getByText(/billed month by month at .* a month/)).toBeVisible();
});

test('the reports chart has a short value axis with the full amount in its tooltip', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/money/reports');
	const axis = page.locator('svg text.axis').first();
	await expect(axis).toBeVisible();
	await expect(axis.locator('title')).not.toHaveText('');
});
