import { expect, test, type Page } from '@playwright/test';

const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);

async function loginAs(page: Page, email: string) {
	expect((await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`)).status()).toBe(204);
}

test('the desk makes a group, sees it in the list and releases its rooms after a confirmation', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/guests');
	await page.getByRole('link', { name: 'Group bookings' }).click();
	await page.getByRole('button', { name: 'New group' }).first().click();
	const form = page.getByRole('dialog', { name: 'New group' });
	await form.getByLabel('Group name').fill('Spec wedding party');
	await form.getByLabel('Departure').fill(day(3));
	await form.getByRole('button', { name: 'Save group' }).click();

	const panel = page.getByRole('dialog', { name: 'Spec wedding party' });
	await expect(panel.getByText('No bookings are linked yet.')).toBeVisible();
	await panel.getByRole('button', { name: 'Release rooms' }).click();
	const ask = page.getByRole('dialog', { name: 'Release the rooms of Spec wedding party?' });
	await ask.getByRole('button', { name: 'Release rooms' }).click();
	await expect(panel.getByText('Released')).toBeVisible();
	await expect(panel.getByRole('button', { name: 'Release rooms' })).toHaveCount(0);
});

test('a code that is not a booking says so in the panel', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/guests/groups');
	await page.getByRole('button', { name: 'New group' }).first().click();
	const form = page.getByRole('dialog', { name: 'New group' });
	await form.getByLabel('Group name').fill('Spec code party');
	await form.getByLabel('Departure').fill(day(3));
	await form.getByRole('button', { name: 'Save group' }).click();
	const panel = page.getByRole('dialog', { name: 'Spec code party' });
	await panel.getByLabel('Booking code to add').fill('NOPE0000');
	await panel.getByRole('button', { name: 'Add booking' }).click();
	await expect(panel.getByText('nothing at this address', { exact: false })).toBeVisible();
});

test('a rooming list adds its bookings and names the lines that failed', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/guests/groups');
	await page.getByRole('button', { name: 'New group' }).first().click();
	const form = page.getByRole('dialog', { name: 'New group' });
	await form.getByLabel('Group name').fill('Spec rooming party');
	await form.getByLabel('Departure').fill(day(3));
	await form.getByRole('button', { name: 'Save group' }).click();
	const panel = page.getByRole('dialog', { name: 'Spec rooming party' });
	await panel.getByLabel('Rooming list file').setInputFiles({ name: 'rooms.csv', mimeType: 'text/csv', buffer: Buffer.from('code\nNOPE0000\n') });
	await expect(panel.getByText('Line 2, NOPE0000: no booking has this code')).toBeVisible();
	await expect(panel.getByText('0 bookings added to the group.')).toBeVisible();
});
