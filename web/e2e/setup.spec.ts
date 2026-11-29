import { expect, test } from '@playwright/test';

test('when every row is done, Setup says so', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	const full = [{ enabled: true }, { enabled: true }];
	for (const p of ['rooms', 'room-types', 'rate-plans', 'staff', 'payment-types', 'automations'])
		await page.route(`**/api/${p}`, (r) => r.fulfill({ json: full }));
	await page.route('**/api/site', (r) => r.fulfill({ json: { photos: [1], amenities: [] } }));
	await page.goto('/setup');
	await expect(page.getByRole('status').filter({ hasText: 'Everything is set up.' })).toBeVisible();
});
