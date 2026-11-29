import { expect, test } from '@playwright/test';

const lines = [
	{ id: 'a1', channel: 'agoda', reason: 'credentials', direction: 'push', status: 'error', message: 'Sending rooms and prices failed: 401 unauthorized', at: '2026-11-23T10:00:00Z' },
	{ id: 'a2', channel: 'agoda', reason: '', direction: 'pull', status: 'ok', message: 'Booking X1 (new) saved.', at: '2026-11-23T09:00:00Z' }
];

test('the sync log shows site, what and why, filters to failures, and sends a failed line again', async ({ page }) => {
	await page.request.get('/api/test/login?email=rita@hotel.com');
	await page.route('**/api/channel/log', (r) => r.fulfill({ json: lines }));
	let again = '';
	await page.route('**/api/channel/log/again**', (r) => {
		again = r.request().url();
		return r.fulfill({ json: { pushed: 3, pulled: 0 } });
	});
	await page.goto('/setup/sync-log');
	const table = page.getByRole('table', { name: 'Sync log' });
	for (const h of ['Time', 'Site', 'What', 'Why', 'Status']) await expect(table.getByRole('columnheader', { name: h })).toBeVisible();
	await expect(table.getByRole('row')).toHaveCount(3);
	await page.getByRole('button', { name: 'Needs you', exact: true }).click();
	await expect(table.getByRole('row')).toHaveCount(2);
	await table.getByRole('button', { name: /Sending rooms/ }).click();
	await expect(page.getByRole('dialog').getByText('The password or key was refused', { exact: false })).toBeVisible();
	await page.getByRole('button', { name: 'Send again' }).click();
	await expect(page.getByRole('status').filter({ hasText: 'Sent again' })).toBeVisible();
	expect(again).toContain('id=a1');
});
