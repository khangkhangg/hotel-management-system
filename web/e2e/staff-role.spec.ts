import { expect, test } from '@playwright/test';

const rows = [
	{ id: 'u1', name: 'Daniel', email: 'daniel@hotel.com', role: 'front_desk', propertyName: 'Main', lastSignInAt: null, status: 'active' }
];

test('an owner changes a role from the Staff list', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	let patched: unknown;
	await page.route('**/api/staff', (r) => r.fulfill({ json: rows }));
	await page.route('**/api/staff/u1', (r) => {
		patched = r.request().postDataJSON();
		return r.fulfill({ json: {} });
	});
	await page.goto('/setup/staff');
	await page.getByRole('button', { name: 'Change role' }).click();
	await page.getByRole('dialog', { name: 'Change role' }).getByLabel('Role').selectOption('revenue');
	await page.getByRole('button', { name: 'Save role' }).click();
	await expect(page.getByText('Daniel is now Revenue.')).toBeVisible();
	expect(patched).toEqual({ role: 'revenue' });
});
