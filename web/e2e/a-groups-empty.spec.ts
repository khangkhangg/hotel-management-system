import { expect, test } from '@playwright/test';

// Runs before the specs that make groups: it needs the hotel with no group yet.

test('an empty group list has one New group button, not two', async ({ page }) => {
	expect((await page.request.get('/api/test/login?email=lan@hotel.com')).status()).toBe(204);
	await page.goto('/guests/groups');
	await expect(page.getByText('No group bookings yet')).toBeVisible({ timeout: 30_000 });
	await expect(page.getByRole('button', { name: 'New group' })).toHaveCount(1);
	await page.getByRole('button', { name: 'New group' }).click();
	await expect(page.getByRole('dialog', { name: 'New group' }).getByLabel('Departure')).not.toHaveValue('');
});

test('a reconfirm link opened with ?lang=ar is in Arabic and reads right to left', async ({ page }) => {
	await page.goto('/reconfirm/00000000-0000-0000-0000-000000000000/' + '0'.repeat(64) + '?lang=ar');
	await expect(page.getByRole('alert')).not.toHaveText('This link is not valid any more.');
	await expect(page.locator('[dir=rtl]').first()).toBeVisible();
});
