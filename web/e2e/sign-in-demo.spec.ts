import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

const roles = [
	['owner', 'Owner', 'Sees every number and every setting.'],
	['manager', 'Manager', 'Runs the day and approves what needs a second pair of eyes.'],
	['front_desk', 'Front desk', 'Checks guests in and out and takes payments.'],
	['revenue', 'Revenue', 'Sets prices and watches how the rooms sell.'],
	['housekeeping', 'Housekeeping', 'Cleans the rooms that are ready first.'],
	['kitchen', 'Kitchen', 'Cooks the meal orders for the day.']
].map(([role, label, description]) => ({ role, label, description }));

const withDemo = async (page: Page) => {
	await page.route('**/api/demo/roles', (route) => route.fulfill({ json: roles }));
	await page.goto('/sign-in');
	await expect(page.getByRole('button', { name: 'Try the demo' })).toBeVisible();
};

const openDemo = async (page: Page) => {
	await page.getByRole('button', { name: 'Try the demo' }).click();
	await expect(page.getByRole('heading', { name: 'Try the demo' })).toBeVisible();
};

for (const [name, width, height] of [['phone', 390, 844], ['desktop', 1440, 900]] as const) {
	test(`sign-in with the demo at ${width}px has no sideways scroll and passes axe`, async ({ page }) => {
		await page.setViewportSize({ width, height });
		await withDemo(page);
		await page.screenshot({ path: `../docs/screenshots/sign-in-${name}-${width}.png`, fullPage: true });
		await openDemo(page);
		await expect(page.getByRole('button', { name: /^Try as / })).toHaveCount(6);
		const fits = await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth);
		expect(fits).toBe(true);
		const result = await new AxeBuilder({ page }).analyze();
		expect(result.violations).toEqual([]);
	});
}

test('sign-in with the demo reads right to left without sideways scroll', async ({ page }) => {
	for (const width of [390, 1440]) {
		await page.setViewportSize({ width, height: 900 });
		await page.route('**/api/demo/roles', (route) => route.fulfill({ json: roles }));
		await page.goto('/sign-in');
		await page.evaluate(() => (document.documentElement.dir = 'rtl'));
		await openDemo(page);
		await expect(page.getByRole('heading', { name: 'Try the demo' })).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)).toBe(true);
	}
});

test('a role card starts the demo as that role', async ({ page }) => {
	await withDemo(page);
	await openDemo(page);
	const login = page.waitForRequest((r) => r.url().endsWith('/api/demo/login') && r.method() === 'POST');
	await page.route('**/api/demo/login', (route) => route.fulfill({ json: {} }));
	await page.getByRole('button', { name: 'Try as Housekeeping' }).click();
	expect((await login).postDataJSON()).toEqual({ role: 'housekeeping' });
});

test('without demo roles only the sign-in form shows', async ({ page }) => {
	await page.route('**/api/demo/roles', (route) => route.fulfill({ status: 404, json: { error: { code: 'not_found', message: 'No' } } }));
	await page.goto('/sign-in');
	await expect(page.getByRole('heading', { name: 'Sign in to your hotel' })).toBeVisible();
	await expect(page.getByRole('heading', { name: 'Try the demo' })).toHaveCount(0);
});
