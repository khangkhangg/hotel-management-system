import { expect, test } from '@playwright/test';

// Inbox on a 390 px phone that loses its connection: the list stays, sending waits for the network.
test.use({ viewport: { width: 390, height: 844 } });

test('offline: the list stays, a note says when it was last updated, and Send is off until the connection returns', async ({ page, context }) => {
	expect((await page.request.get('/api/test/login?email=mai@hotel.com')).status()).toBe(204);
	const res = 'res-1';
	await page.route(/\/api\/messages$/, (r) => r.fulfill({ json: [{ reservationId: res, code: 'MSG1', guest: 'Waiting Guest', last: 'Can we check in early?', lastSender: 'guest', lastAt: '2026-11-25T07:00:00Z', unread: 1 }] }));
	await page.route(/\/api\/(reviews|alerts\/?|change-requests)$/, (r) => r.fulfill({ json: [] }));
	await page.route(new RegExp(`/api/reservations/${res}/messages$`), (r) => r.fulfill({ json: [{ sender: 'guest', body: 'Can we check in early?', createdAt: '2026-11-25T07:00:00Z' }] }));
	await page.route(new RegExp(`/api/reservations/${res}$`), (r) => r.fulfill({ json: { code: 'MSG1', status: 'confirmed', rooms: [{ id: 'x', from: '2026-12-10', to: '2026-12-12' }] } }));

	await page.goto('/inbox');
	await page.getByRole('list', { name: 'Waiting for an answer' }).getByRole('listitem').first().click();
	await page.getByRole('textbox', { name: 'Reply' }).fill('Yes, from noon.');
	const send = page.getByRole('button', { name: /^Send/ });
	await expect(send).toBeEnabled();

	await context.setOffline(true);
	await expect(page.getByRole('status').filter({ hasText: 'Offline. Last updated' })).toContainText('Take and Send need a connection.');
	await expect(send).toBeDisabled();
	expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);

	await context.setOffline(false);
	await expect(page.getByText('Offline. Last updated')).toHaveCount(0);
	await expect(send).toBeEnabled();
});
