import { expect, test, type Page } from '@playwright/test';
import { tickPolicies } from './auto-helpers.ts';

const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);
async function loginAs(page: Page, email: string) {
	expect((await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`)).status()).toBe(204);
}
async function openNew(page: Page) {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/guests/groups');
	await page.getByRole('button', { name: 'New group' }).first().click();
	return page.getByRole('dialog', { name: 'New group' });
}

test('a new group opens with the departure a day after arrival and Save is never disabled', async ({ page }) => {
	const form = await openNew(page);
	const arrival = await form.getByLabel('Arrival').inputValue();
	const next = new Date(Date.parse(arrival) + 86400000).toISOString().slice(0, 10);
	await expect(form.getByLabel('Departure')).toHaveValue(next);
	await expect(form.getByRole('button', { name: 'Save group' })).toBeEnabled();
});

test('an empty name is refused beside the name field', async ({ page }) => {
	const form = await openNew(page);
	await form.getByRole('button', { name: 'Save group' }).click();
	await expect(form.getByLabel('Group name')).toHaveAttribute('aria-invalid', 'true');
	await expect(form.getByText('Give the group a name.')).toBeVisible();
});

test('swapped dates mark only the departure, and a bad email marks only the email', async ({ page }) => {
	const form = await openNew(page);
	await form.getByLabel('Group name').fill('Loop errors party');
	await form.getByLabel('Arrival').fill(day(10));
	await form.getByLabel('Departure').fill(day(8));
	await form.getByLabel('Contact email').fill('not-an-email');
	await form.getByRole('button', { name: 'Save group' }).click();
	await expect(form.getByLabel('Departure')).toHaveAttribute('aria-invalid', 'true');
	await expect(form.getByText('Departure must be after arrival.')).toBeVisible();
	await expect(form.getByLabel('Contact email')).toHaveAttribute('aria-invalid', 'true');
	await expect(form.getByLabel('Release unused rooms on')).not.toHaveAttribute('aria-invalid', 'true');
	await expect(form.getByLabel('Group name')).not.toHaveAttribute('aria-invalid', 'true');
});

test('adding a booking updates the count at once, and a booking can be taken out again', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Arrival').fill(day(175));
	await page.getByLabel('Departure').fill(day(177));
	await page.getByRole('button', { name: 'Show rooms' }).click();
	await page.getByRole('button', { name: 'Select room' }).first().click();
	await page.getByLabel('Full name').fill('Gina Grouped');
	await page.getByLabel('Email').fill('gina.grouped@example.com');
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
	await tickPolicies(page);
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	await expect(page.getByRole('heading', { name: 'Your booking is confirmed' })).toBeVisible();
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/guests');
	await page.getByRole('searchbox', { name: 'Search by name, email or phone' }).fill('Gina Grouped');
	await page.getByRole('button', { name: 'Gina Grouped' }).first().click();
	const code = (await page.getByRole('dialog', { name: 'Gina Grouped' }).locator('.stays a').first().textContent())!.trim();

	await page.goto('/guests/groups');
	await page.getByRole('button', { name: 'New group' }).first().click();
	const form = page.getByRole('dialog', { name: 'New group' });
	await form.getByLabel('Group name').fill('Loop link party');
	await form.getByLabel('Arrival').fill(day(175));
	await form.getByLabel('Departure').fill(day(177));
	await form.getByRole('button', { name: 'Save group' }).click();
	const panel = page.getByRole('dialog', { name: 'Loop link party' });
	await expect(panel.getByText('0 of 5')).toBeVisible();
	await panel.getByLabel('Booking code to add').fill('NOPE0000');
	await panel.getByRole('button', { name: 'Add booking' }).click();
	await expect(panel.getByText('No booking has this code.')).toBeVisible();
	await panel.getByLabel('Booking code to add').fill(code);
	await panel.getByRole('button', { name: 'Add booking' }).click();
	await expect(panel.getByText('1 of 5')).toBeVisible();
	expect((await panel.locator('.stays a').first().boundingBox())!.height).toBeGreaterThanOrEqual(43.5);
	await panel.getByRole('button', { name: `Remove booking ${code}` }).click();
	const ask = page.getByRole('dialog', { name: new RegExp(`Remove booking ${code}`) });
	await ask.getByRole('button', { name: 'Remove booking' }).click();
	await expect(panel.getByText('0 of 5')).toBeVisible();
	await expect(panel.getByText('No bookings are linked yet.')).toBeVisible();
});

test('a released group is marked Released in the list', async ({ page }) => {
	const form = await openNew(page);
	const name = `Loop released ${Date.now()}`;
	await form.getByLabel('Group name').fill(name);
	await form.getByRole('button', { name: 'Save group' }).click();
	const panel = page.getByRole('dialog', { name });
	await panel.getByRole('button', { name: 'Release rooms' }).click();
	await page.getByRole('dialog', { name: /Release the rooms of/ }).getByRole('button', { name: 'Release rooms' }).click();
	await expect(panel.getByText('Released', { exact: true })).toBeVisible();
	await panel.getByRole('button', { name: 'Close' }).click();
	await expect(page.getByRole('row', { name: new RegExp(name) }).getByText('Released', { exact: true })).toBeVisible();
});

test('a field error goes away when the field is fixed', async ({ page }) => {
	const form = await openNew(page);
	await form.getByRole('button', { name: 'Save group' }).click();
	await expect(form.getByText('Give the group a name.')).toBeVisible();
	await form.getByLabel('Group name').fill('Fixed name');
	await expect(form.getByText('Give the group a name.')).toBeHidden();
});

test('count fields take digits only and ask a phone for the number keypad', async ({ page }) => {
	const form = await openNew(page);
	const rooms = form.getByLabel('Rooms in the block');
	await expect(rooms).toHaveAttribute('inputmode', 'numeric');
	await rooms.fill('');
	await rooms.pressSequentially('a1b2');
	await expect(rooms).toHaveValue('12');
	await page.keyboard.press('Escape');
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/rooms');
	await page.getByRole('button', { name: 'Add room type' }).click();
	const size = page.getByRole('dialog', { name: 'Add room type' }).getByLabel('Size in square metres');
	await size.pressSequentially('3x2');
	await expect(size).toHaveValue('32');
});
