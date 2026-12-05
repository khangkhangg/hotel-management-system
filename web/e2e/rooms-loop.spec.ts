import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	expect((await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`)).status()).toBe(204);
}

for (const [who, email] of [['front desk', 'lan@hotel.com'], ['manager', 'mai@hotel.com']] as const) {
	test(`${who}: clean rooms fold into one line per floor and a search finds a room`, async ({ page }) => {
		await loginAs(page, email);
		await page.goto('/rooms');
		const fold = page.getByText(/Floor \d+: \d+ clean rooms/).first();
		await expect(fold).toBeVisible();
		const inside = page.locator('details.fold').first().getByRole('row');
		await expect(inside.nth(1)).toBeHidden();
		await fold.click();
		await expect(inside.nth(1)).toBeVisible();
		const number = (await inside.nth(1).getByRole('cell').first().innerText()).trim().split(/\s/)[0];
		await page.reload();
		await page.getByRole('searchbox', { name: 'Find a room' }).fill(number);
		await expect(page.getByRole('row', { name: new RegExp(`^${number} `) }).first()).toBeVisible();
		await expect(page.locator('details.fold')).toHaveCount(0);
	});
}

test('a search with no match says what was searched', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/rooms');
	await page.getByRole('searchbox', { name: 'Find a room' }).fill('zzz');
	await expect(page.getByText(/No room matches/)).toBeVisible();
});

test('the manager gets a reason beside the field, not a dead button, in the add room and room type panels', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/rooms');
	await page.getByRole('button', { name: 'Add room', exact: true }).click();
	const room = page.getByRole('dialog', { name: 'Add room' });
	await expect(room.getByRole('button', { name: 'Create room' })).toBeEnabled();
	await room.getByRole('button', { name: 'Create room' }).click();
	await expect(room.getByLabel('Room number')).toHaveAttribute('aria-invalid', 'true');
	await expect(room.getByText('Enter a room number.')).toBeVisible();
	await room.getByRole('button', { name: 'Cancel' }).click();
	await page.getByRole('button', { name: 'Add room type' }).click();
	const type = page.getByRole('dialog', { name: 'Add room type' });
	await type.getByRole('button', { name: 'Create room type' }).click();
	await expect(type.getByLabel('Room type name')).toHaveAttribute('aria-invalid', 'true');
	await expect(type.getByText('Name the room type.')).toBeVisible();
});

test('the found something panel says what is missing', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/rooms');
	await page.getByRole('button', { name: 'Found something' }).click();
	const panel = page.getByRole('dialog', { name: 'Found something' });
	await panel.getByRole('button', { name: 'Log item' }).click();
	await expect(panel.getByLabel('What is it')).toHaveAttribute('aria-invalid', 'true');
	await expect(panel.getByText('Say what you found.')).toBeVisible();
});
