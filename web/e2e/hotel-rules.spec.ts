import { expect, test } from '@playwright/test';

test('Hotel rules lists the country packs, refuses an unchecked one and saves VAT for a checked one', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	const rules = { country: 'VN', vatPercent: 10, packs: [{ country: 'VN', verified: true }, { country: 'IN', verified: false }] };
	await page.route('**/api/rules', (r) => (r.request().method() === 'PUT' ? r.fulfill({ status: 204 }) : r.fulfill({ json: rules })));
	await page.goto('/setup/rules');
	await expect(page.getByRole('heading', { name: 'Hotel rules', level: 1 })).toBeVisible();
	await page.getByLabel('Country').selectOption('IN');
	await expect(page.getByRole('button', { name: 'Save rules' })).toBeDisabled();
	await expect(page.getByText('The rules for India have not been checked yet')).toBeVisible();
	await page.getByLabel('Country').selectOption('VN');
	await page.getByLabel('VAT percent').fill('8');
	const put = page.waitForRequest((q) => q.method() === 'PUT' && q.url().endsWith('/api/rules'));
	await page.getByRole('button', { name: 'Save rules' }).click();
	expect((await put).postDataJSON()).toEqual({ country: 'VN', vatPercent: 8 });
	await expect(page.getByRole('status').filter({ hasText: 'Rules saved' })).toBeVisible();
	await expect(page.getByRole('link', { name: 'Check-out rules' })).toBeVisible();
});

test('a manager asks the owner for a rule change and the owner answers in a panel', async ({ page }) => {
	await page.request.get('/api/test/login?email=mai@hotel.com');
	await page.goto('/setup/rules');
	await expect(page.getByRole('button', { name: 'Save rules' })).toHaveCount(0);
	await page.getByRole('button', { name: 'Ask the owner for a change' }).click();
	const ask = page.getByRole('dialog', { name: 'Ask the owner for a change' });
	await ask.getByLabel('What should change?').fill('Please set VAT to 10');
	await ask.getByRole('button', { name: 'Send ask' }).click();
	await expect(page.getByRole('button', { name: /Please set VAT to 10/ })).toBeVisible();

	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.goto('/setup/rules');
	await page.getByRole('button', { name: /Please set VAT to 10/ }).click();
	const panel = page.getByRole('dialog', { name: /^Ask from/ });
	await panel.getByRole('button', { name: 'Mark done' }).click();
	await expect(page.getByRole('button', { name: /Please set VAT to 10/ })).toContainText('Done');
});
