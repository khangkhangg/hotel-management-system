import { expect, test, type Locator, type Page } from '@playwright/test';

// The row actions sit in one menu: open the menus in turn until one has the item, then pick it.
async function pickAction(scope: Page | Locator, name: string | RegExp) {
	const page = 'page' in scope && typeof scope.page === 'function' ? scope.page() : (scope as Page);
	const menus = scope.getByRole('button', { name: 'Actions' });
	await menus.first().waitFor();
	for (let i = 0, n = await menus.count(); i < n; i++) {
		await menus.nth(i).click();
		const item = page.getByRole('menuitem', { name });
		if (await item.first().waitFor({ timeout: 1000 }).then(() => true, () => false)) return item.first().click();
		await page.keyboard.press('Escape');
	}
	throw new Error(`no row menu has ${name}`);
}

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
	await pickAction(page, 'Change role');
	await page.getByRole('dialog', { name: 'Change role' }).getByLabel('Role').selectOption('revenue');
	await page.getByRole('button', { name: 'Save role' }).click();
	await expect(page.getByText('Daniel is now Revenue.')).toBeVisible();
	expect(patched).toEqual({ role: 'revenue' });
});
