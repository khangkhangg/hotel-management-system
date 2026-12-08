import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

// A page that is still fading in fails the contrast check, so the pages here do not animate.
test.use({ reducedMotion: 'reduce' });

test('the owner sets a seller price, hides an extra there and sells a package; the desk sees no cost', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.goto('/prices/sales');
	await page.getByRole('button', { name: 'Add channel or seller' }).click();
	await page.getByLabel('Name', { exact: true }).fill('Saigon Tours');
	await page.getByLabel('Added to your price (%)').fill('0');
	await page.getByLabel('Commission (%)').fill('12');
	await page.getByRole('button', { name: 'Save channel' }).click();
	await expect(page.getByRole('status')).toHaveText('The channel is saved.');

	await page.goto('/extras');
	await page.getByRole('button', { name: 'Add extra' }).click();
	await page.getByLabel('Name', { exact: true }).fill('City tour');
	await page.getByLabel('Price', { exact: true }).fill('40');
	await page.getByLabel('Cost to you').fill('20');
	await page.getByLabel('Saigon Tours', { exact: true }).fill('34');
	await page.getByRole('dialog').getByRole('button', { name: 'Add extra' }).click();
	const row = page.getByRole('row', { name: /City tour/ });
	await expect(row).toContainText('34');
	await expect(row).toContainText('50%');

	// not sold on a seller hides it there, and the table says so in words
	await page.getByRole('button', { name: 'City tour' }).click();
	// The label covers the box with a 44 px target, so a guest taps the label.
	await page.getByText('Not sold here').click();
	await expect(page.getByLabel('Not sold here')).toBeChecked();
	await expect(page.getByText('Hidden from Saigon Tours.')).toBeVisible();
	await page.getByRole('button', { name: 'Save City tour' }).click();
	await expect(row).toContainText('not on Saigon Tours');

	await page.getByRole('button', { name: 'Seller packages' }).click();
	await page.getByRole('button', { name: 'New seller package' }).click();
	await page.getByLabel('Package name').fill('Tour plan');
	await page.getByLabel('Seller', { exact: true }).selectOption({ label: 'Saigon Tours' });
	await page.getByLabel('Room price for the stay').fill('100');
	await page.getByText('City tour', { exact: true }).click();
	await expect(page.getByLabel('City tour', { exact: true })).toBeChecked();
	await page.getByLabel('Price the guest sees').fill('150');
	await expect(page.getByText('Commission 12%')).toBeVisible();
	await page.getByRole('button', { name: 'Save package' }).click();
	await expect(page.getByRole('heading', { name: 'Seller packages (1)' })).toBeVisible();
	await expect(page.getByRole('row', { name: /Tour plan/ })).toContainText('150');
	expect(await new AxeBuilder({ page }).analyze().then((r) => r.violations)).toEqual([]);

	// the front desk sees the prices, never the cost, the margin or the revenue
	await page.request.get('/api/test/login?email=daniel@hotel.com');
	await page.goto('/extras');
	await expect(page.getByRole('columnheader', { name: 'Base price' })).toBeVisible();
	await expect(page.getByRole('columnheader', { name: 'Other prices' })).toBeVisible();
	for (const name of ['Cost', 'Margin', 'Revenue']) await expect(page.getByRole('columnheader', { name })).toHaveCount(0);
	await expect(page.getByRole('button', { name: 'Add extra' })).toHaveCount(0);
});

for (const width of [375, 744]) {
	test(`the extras screen and its panels do not scroll sideways at ${width}px`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await page.request.get('/api/test/login?email=owner@hotel.com');
		await page.goto('/extras');
		await expect(page.getByRole('heading', { name: 'Extras' }).first()).toBeVisible();
		const wide = () => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth);
		expect(await wide()).toBe(true);
		await page.getByRole('button', { name: 'Add extra' }).first().click();
		await expect(page.getByLabel('Cost to you')).toBeVisible();
		expect(await wide()).toBe(true);
	});
}
