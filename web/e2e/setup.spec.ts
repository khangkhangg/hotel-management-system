import { expect, test } from '@playwright/test';

test('when every row is done, Setup says so', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	const full = [{ enabled: true }, { enabled: true }];
	for (const p of ['rooms', 'room-types', 'rate-plans', 'staff', 'payment-types', 'automations'])
		await page.route(`**/api/${p}`, (r) => r.fulfill({ json: full }));
	await page.route('**/api/site', (r) => r.fulfill({ json: { photos: [1], amenities: [], texts: { en: { houseRules: 'No smoking' } }, logo: 'logo.png' } }));
	const more: Record<string, unknown> = {
		'public-contact': { address: '1 Test Street', phone: '' },
		rules: { country: 'VN' },
		'site/rooms': [{ photos: [1], descriptions: { en: 'A quiet room' } }],
		'price-grid**': [{ days: [{ price: 100 }] }]
	};
	for (const [path, json] of Object.entries(more)) await page.route(`**/api/${path}`, (r) => r.fulfill({ json }));
	await page.goto('/setup');
	await expect(page.getByRole('status').filter({ hasText: 'Everything is set up.' })).toBeVisible();
});
