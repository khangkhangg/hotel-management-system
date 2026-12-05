import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

const signInAs = async (page: Page, email: string) => {
	await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
};

test('an ordinary owner is refused on every admin route and sees why', async ({ page }) => {
	await signInAs(page, 'owner@hotel.com');
	for (const path of ['/api/admin/me', '/api/admin/organizations', '/api/admin/users', '/api/admin/health']) {
		expect((await page.request.get(path)).status(), path).toBe(403);
	}
	await page.goto('/admin');
	await expect(page.getByText('You do not have access to platform admin.')).toBeVisible();
	await expect(page.getByRole('heading', { name: 'Organizations' })).toHaveCount(0);
});

test('a visitor who is not signed in is sent away from admin', async ({ page }) => {
	expect((await page.request.get('/api/admin/organizations')).status()).toBe(401);
});

test('the platform admin lists organizations, opens one read only and changes its plan', async ({ page }) => {
	await signInAs(page, 'nobody@hotel.com');
	await page.goto('/admin');
	await page.getByRole('button', { name: 'Sample Hotel' }).click();
	await expect(page.getByRole('status').first()).toContainText('Read-only view of Sample Hotel');
	await expect(page.getByRole('heading', { name: 'Owners and team' })).toBeVisible();
	await page.getByLabel('Plan').fill('pro');
	await page.getByRole('button', { name: 'Save organization' }).click();
	await expect(page.getByText('Saved.')).toBeVisible();
	await page.getByLabel('Plan').fill('standard');
	await page.getByRole('button', { name: 'Save organization' }).click();
	await expect(page.getByText('Saved.')).toBeVisible();
});

test('users and system pages show their data', async ({ page }) => {
	await signInAs(page, 'nobody@hotel.com');
	await page.goto('/admin/users');
	await expect(page.getByText('owner@hotel.com')).toBeVisible();
	await expect(page.getByText('Active').first()).toBeVisible();
	await expect(page.getByText('active', { exact: true })).toHaveCount(0);
	await page.goto('/admin/system');
	await expect(page.getByText('Migrations', { exact: true })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Reseed the demo hotel' })).toBeVisible();
});

for (const [name, width, height] of [['phone', 390, 844], ['tablet', 744, 1024], ['desktop', 1440, 900]] as const) {
	test(`admin pages at ${width}px have no sideways scroll, pass axe and read right to left`, async ({ page }) => {
		await page.setViewportSize({ width, height });
		await signInAs(page, 'nobody@hotel.com');
		for (const [path, heading] of [['/admin', 'Organizations'], ['/admin/users', 'Users'], ['/admin/system', 'System']]) {
			await page.goto(path);
			await expect(page.getByRole('heading', { name: heading, level: 1 })).toBeVisible();
			await expect(page.getByRole('searchbox').or(page.getByRole('button', { name: 'Reseed the demo hotel' }))).toBeVisible();
			const fits = () => page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth);
			expect(await fits(), `${path} fits`).toBe(true);
			expect((await new AxeBuilder({ page }).analyze()).violations, `${path} axe`).toEqual([]);
			await page.screenshot({ path: `../docs/screenshots/admin${path.replace('/admin', '') || '-organizations'}-${name}-${width}.png`.replace('//', '/') });
			await page.evaluate(() => (document.documentElement.dir = 'rtl'));
			expect(await fits(), `${path} fits right to left`).toBe(true);
			await page.evaluate(() => (document.documentElement.dir = 'ltr'));
		}
		await page.goto('/admin');
		await page.getByRole('button', { name: 'Sample Hotel' }).click();
		await expect(page.getByRole('heading', { name: 'Owners and team' })).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)).toBe(true);
		expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
		await page.screenshot({ path: `../docs/screenshots/admin/organization-${name}-${width}.png`, fullPage: true });
	});
}

test('removing an owner asks first and Keep leaves them in place', async ({ page }) => {
	await signInAs(page, 'nobody@hotel.com');
	await page.goto('/admin');
	await page.getByRole('button', { name: 'Sample Hotel' }).click();
	await page.getByLabel('Owner email').fill('extra.owner@hotel.com');
	await page.getByRole('button', { name: 'Add owner' }).click();
	await page.getByRole('button', { name: 'Remove owner extra.owner@hotel.com' }).click();
	await expect(page.getByRole('dialog', { name: 'Remove extra.owner@hotel.com as an owner?' })).toBeVisible();
	await page.getByRole('button', { name: 'Keep it as it is' }).click();
	await expect(page.getByText('extra.owner@hotel.com')).toBeVisible();
	await page.getByRole('button', { name: 'Remove owner extra.owner@hotel.com' }).click();
	await page.getByRole('button', { name: 'Remove', exact: true }).click();
	await expect(page.getByText('extra.owner@hotel.com')).toHaveCount(0);
});
