import { expect, test, type Page } from '@playwright/test';
import { api } from './auto-helpers.ts';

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

test('a manager row on a desktop keeps its controls on one line, the rest behind More', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/rooms');
	await expect(page.getByText(/Floor \d: \d+ clean rooms/).first()).toBeVisible();
	await page.waitForLoadState('networkidle');
	const rooms = (await api<{ id: string; number: string; status: string }[]>(page, 'GET', '/api/rooms')).body;
	const room = rooms.find((r) => r.number === '101')!;
	if (room.status !== 'dirty') await api(page, 'PATCH', `/api/rooms/${room.id}/status`, { status: 'dirty' });
	await page.reload();
	const row = page.getByRole('row', { name: /^101/ }).first();
	await expect(row.getByRole('button', { name: /^Mark clean/ })).toBeVisible();
	const tops = await row.getByRole('cell').last().locator('button, a').evaluateAll((els) => els.filter((e) => e.getBoundingClientRect().width).map((e) => Math.round(e.getBoundingClientRect().top)));
	expect(new Set(tops).size).toBe(1);
	await row.getByRole('button', { name: /More actions for room 101/ }).click();
	await expect(page.getByRole('menuitem', { name: 'Needs inspection' })).toBeVisible();
	await expect(page.getByRole('menuitem', { name: 'Report problem' })).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(page.getByRole('menuitem', { name: 'Report problem' })).toBeHidden();
});

test('a segmented control does not stretch across a wide screen', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/guests');
	await expect(page.getByRole('button', { name: 'All guests' })).toBeVisible();
	const box = await page.locator('.segmented').first().boundingBox();
	expect(box!.width).toBeLessThanOrEqual(3 * 14 * 16 + 1);
});

test('a housekeeper marked off sick no longer offers the sick button', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/rooms');
	await page.getByRole('button', { name: 'By person' }).click();
	await page.getByRole('button', { name: 'Mark Bao Tran off sick' }).click();
	await page.getByRole('dialog').getByRole('button', { name: 'Mark off sick' }).click();
	await expect(page.getByText('Bao Tran is marked off sick.')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Mark Bao Tran off sick' })).toHaveCount(0);
	await api(page, 'DELETE', `/api/team/sick/${(await api<{ off: { id: string; name: string }[] }>(page, 'GET', '/api/team/plan')).body.off.find((o) => o.name === 'Bao Tran')!.id}`);
});
