import { expect, test } from '@playwright/test';

// Runs before the specs that make groups: it needs the hotel with no group yet.

test('an empty group list has one New group button, not two', async ({ page }) => {
	expect((await page.request.get('/api/test/login?email=lan@hotel.com')).status()).toBe(204);
	await page.goto('/guests/groups');
	await expect(page.getByText('No group bookings yet')).toBeVisible({ timeout: 30_000 });
	await expect(page.getByRole('button', { name: 'New group' })).toHaveCount(1);
});
