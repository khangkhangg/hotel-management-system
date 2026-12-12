import { expect, test } from '@playwright/test';

const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);

test.beforeEach(async ({ page }) => {
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.setViewportSize({ width: 1280, height: 900 });
});

test('a panel with nothing left to do has no footer strip', async ({ page }) => {
	await page.goto('/guests/groups');
	await page.getByRole('button', { name: 'New group' }).first().click();
	const form = page.getByRole('dialog', { name: 'New group' });
	await form.getByLabel('Group name').fill('Footer party');
	await form.getByLabel('Departure').fill(day(3));
	await form.getByRole('button', { name: 'Save group' }).click();
	const panel = page.getByRole('dialog', { name: 'Footer party' });
	await expect(panel.locator('footer')).toBeVisible();
	await panel.getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: 'Release rooms' }).click();
	await page.getByRole('dialog', { name: /Release the rooms/ }).getByRole('button', { name: 'Release rooms' }).click();
	await expect(panel.getByText('Released', { exact: true })).toBeVisible();
	await expect(panel.locator('footer')).toBeHidden();
});

test('the lost table keeps short values on one line at 1280', async ({ page }) => {
	await page.goto('/lost-and-found');
	await page.getByRole('button', { name: 'Log an item' }).first().click();
	const form = page.getByRole('dialog', { name: 'Log an item' });
	await form.getByLabel('What is it').fill('Black umbrella');
	await form.getByLabel('Kept in').fill('Room 105');
	await form.getByRole('button', { name: 'Log item' }).click();
	const row = page.getByRole('row').filter({ hasText: 'Black umbrella' }).first();
	await expect(row).toBeVisible();
	const tall = await row.locator('td').evaluateAll((cells) =>
		cells.filter((td) => ['Black umbrella', 'Room 105'].includes(td.textContent!.trim())).map((td) => {
			const range = document.createRange();
			range.selectNodeContents(td.querySelector('p, strong, span') ?? td);
			return new Set([...range.getClientRects()].map((r) => Math.round(r.top))).size;
		})
	);
	expect(tall.length).toBeGreaterThan(1);
	expect(Math.max(...tall)).toBe(1);
});
