import { expect, test } from '@playwright/test';

const profile = {
	id: 'agoda', mode: 'direct', name: 'Agoda', recommended: false, fields: ['hotelId', 'secret'], steps: ['Ask Agoda for a key'], reaches: [], verified: true,
	secretHint: '', bookings: true, access: '', connectable: true, markets: ['ALL']
};
const connection = { mode: 'direct', provider: 'agoda', externalHotelId: 'H1', baseUrl: '', hasSecret: true, enabled: false };

test('Connections counts the steps done and says when a site is not updating', async ({ page }) => {
	await page.request.get('/api/test/login?email=mai@hotel.com');
	await page.route('**/api/channel/providers', (r) => r.fulfill({ json: [profile] }));
	await page.route('**/api/channel', (r) => r.fulfill({ json: { connection, maps: [{ ratePlanId: 'p1', externalRoomId: 'R1', externalRateId: 'P1' }] } }));
	await page.route('**/api/rate-plans', (r) => r.fulfill({ json: [{ id: 'p1', name: 'Flexible', roomTypeId: 'rt1' }] }));
	await page.route('**/api/channel/status', (r) =>
		r.fulfill({ json: { connected: true, provider: 'agoda', state: 'error', at: '2026-11-23T10:00:00Z', message: 'Sending rooms and prices failed: 401', fix: 'credentials' } })
	);
	await page.goto('/setup/channels');
	await expect(page.getByText('3 of 4 steps done')).toBeVisible();
	await expect(page.getByRole('alert').filter({ hasText: 'Sending rooms and prices failed' })).toBeVisible();
});
