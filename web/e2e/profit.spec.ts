import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

// A page that is still fading in fails the contrast check, so the pages here do not animate.
test.use({ reducedMotion: 'reduce' });

test('an owner adds costs and reads the profit statement with what is missing', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.goto('/money/profit');
	await expect(page.getByRole('heading', { name: 'Profit', level: 1 })).toBeVisible();
	await expect(page.getByText('Add pay rates and fixed costs to see profit.')).toBeVisible();

	await page.getByRole('button', { name: 'Add costs' }).click();
	await page.getByRole('button', { name: 'Add a fixed cost' }).click();
	await page.getByLabel('Name', { exact: true }).fill('Rent');
	await page.getByLabel('Cost per month').fill('3000');
	await page.getByLabel('Staff cost target, percent of revenue').fill('150');
	await page.getByRole('button', { name: 'Save costs' }).click();
	await expect(page.getByText('Use a number from 0 to 100.')).toBeVisible();
	await page.getByLabel('Staff cost target, percent of revenue').fill('28');
	await page.getByRole('button', { name: 'Save costs' }).click();

	// the figure is marked as an estimate and names what is missing: no staff hours yet, or (once other specs clocked hours) a staff member without a pay rate
	await expect(page.getByRole('status').filter({ hasText: /Staff hours|Pay rate for/ })).toBeVisible();
	const statement = page.getByRole('table', { name: 'Profit statement' });
	await expect(statement.getByRole('row', { name: /Fixed costs/ })).toBeVisible();
	await expect(statement.getByRole('row', { name: /Profit estimate/ })).toBeVisible();

	// a row opens its parts and where they come from
	await statement.getByRole('button', { name: 'Fixed costs', exact: true }).click();
	await expect(page.getByText('Rent', { exact: true })).toBeVisible();
	expect(await new AxeBuilder({ page }).analyze().then((r) => r.violations)).toEqual([]);
});

for (const width of [375, 744]) {
	test(`the screen and its panel do not scroll sideways at ${width}px`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await page.request.get('/api/test/login?email=owner@hotel.com');
		await page.goto('/money/profit');
		await expect(page.getByRole('heading', { name: 'Profit', level: 1 })).toBeVisible();
		await page.getByRole('button', { name: /^(Add|Edit) costs$/ }).click(); // the first spec may already have saved costs
		await expect(page.getByLabel('Staff cost target, percent of revenue')).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
	});
}

test('only the owner may open the screen', async ({ page }) => {
	for (const email of ['daniel@hotel.com', 'rita@hotel.com']) {
		await page.request.get(`/api/test/login?email=${email}`);
		await page.goto('/money/profit');
		await expect(page.getByRole('heading', { name: /^You cannot open / })).toBeVisible();
	}
});
