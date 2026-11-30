import { expect, test } from '@playwright/test';

test('the owner sets a chain rate plan and a property adds it to a room type', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.goto('/chain-plans');
	await page.getByRole('button', { name: 'New chain rate plan' }).click();
	await page.getByLabel('Name').fill('Chain flexible');
	await page.getByLabel('Free cancellation until (days before arrival)').fill('3');
	await page.getByRole('button', { name: 'Add rate plan' }).click();
	await expect(page.getByRole('cell', { name: 'Chain flexible' })).toBeVisible();
	await page.getByRole('button', { name: 'Add to this property' }).click();
	await expect(page.getByRole('status').filter({ hasText: 'Chain flexible is now a rate plan at this property.' })).toBeVisible();
});

test('the owner stops a chain plan after a dialog and it can no longer be added', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.goto('/chain-plans');
	await page.getByRole('button', { name: 'New chain rate plan' }).click();
	await page.getByLabel('Name').fill('Chain stoppable');
	await page.getByRole('button', { name: 'Add rate plan' }).click();
	await page.getByRole('button', { name: 'Chain stoppable' }).click();
	await page.getByRole('button', { name: 'Stop this plan' }).click();
	await expect(page.getByRole('dialog', { name: 'Stop Chain stoppable?' })).toContainText('Hotels that already added it keep it');
	await page.getByRole('button', { name: 'Stop plan' }).click();
	await expect(page.getByRole('cell', { name: 'Stopped' })).toBeVisible();
	await page.getByRole('button', { name: 'Chain stoppable' }).click();
	await expect(page.getByText('Stopped. Hotels can no longer add it.')).toBeVisible();
	await expect(page.getByRole('dialog').getByRole('button', { name: 'Add to this property' })).toHaveCount(0);
	await page.keyboard.press('Escape');
	await expect(page.getByRole('row', { name: /Chain stoppable/ }).getByRole('button', { name: 'Add to this property' })).toHaveCount(0);
});

test('a manager sees the chain plans but cannot set one', async ({ page }) => {
	await page.request.get('/api/test/login?email=mai@hotel.com');
	await page.goto('/chain-plans');
	await expect(page.getByRole('cell', { name: 'Chain flexible' })).toBeVisible();
	await expect(page.getByRole('button', { name: 'New chain rate plan' })).toHaveCount(0);
});
