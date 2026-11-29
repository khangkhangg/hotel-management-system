import { expect, test } from '@playwright/test';

const entry = {
	id: 'e1', at: '2026-11-23T10:00:00Z', actor: { id: 'u1', name: 'Mai Tran', role: 'manager' }, viewAs: '', action: 'user.role_changed',
	target: { type: 'user', id: 'u2', label: 'Daniel' }, before: { role: 'front_desk' }, after: { role: 'manager' }, reason: 'Covers nights',
	device: 'Chrome on Windows', ip: '10.0.0.7', place: 'Da Nang', traceId: 'trace-1'
};

test('an activity row opens a panel with who, when, what changed and why', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.route('**/api/activity?**', (r) => r.fulfill({ json: { items: [entry], nextCursor: null } }));
	await page.route('**/api/staff', (r) => r.fulfill({ json: [] }));
	await page.goto('/setup/activity');
	await page.getByRole('button', { name: /changed Daniel/ }).click();
	const panel = page.getByRole('dialog');
	await expect(panel.getByText('Covers nights')).toBeVisible();
	await expect(panel.getByText('Chrome on Windows')).toBeVisible();
	await expect(panel.getByText('Mai Tran')).toBeVisible();
	await panel.getByRole('button', { name: 'Close' }).click();
	await expect(panel).toBeHidden();
});
