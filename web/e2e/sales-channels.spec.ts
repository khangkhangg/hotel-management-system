import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

// A page that is still fading in fails the contrast check, so the pages here do not animate.
test.use({ reducedMotion: 'reduce' });

test('an owner adds a channel, sees its effect before saving, then finds it on the price ladder', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.goto('/prices/sales');
	await expect(page.getByRole('heading', { name: 'Channels and sales', level: 1 })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Channels and sales', pressed: true })).toBeVisible();

	// The ladder starts with the own website: the Deluxe plan sells at $120.00 a night.
	const ladder = page.getByRole('table', { name: 'Price for one night' });
	await expect(ladder.getByRole('row', { name: /Own website/ })).toContainText('$120.00');
	await expect(page.getByRole('heading', { name: 'No channels yet' })).toBeVisible();

	await page.getByRole('button', { name: 'Add channel or seller' }).click();
	await page.getByLabel('Name', { exact: true }).fill('Booking.com');
	await page.getByLabel('Added to your price (%)').fill('12');
	await page.getByLabel('Commission (%)').fill('18');
	// 12% on $120.00 is $134.40, 18% of that is $24.19 (rounded), so the hotel keeps $110.21.
	const effect = page.getByRole('region', { name: 'Effect on one night' });
	await expect(effect).toContainText('$134.40');
	await expect(effect).toContainText('$24.19');
	await expect(effect).toContainText('$110.21');
	await expect(page.getByRole('table', { name: 'Your channels and sellers' })).toHaveCount(0);

	// A rule over 100% is refused with words, and nothing is saved.
	await page.getByLabel('Added to your price (%)').fill('120');
	await page.getByRole('button', { name: 'Save channel' }).click();
	await expect(page.getByText('Type a percent between 0 and 100')).toBeVisible();
	await page.getByLabel('Added to your price (%)').fill('12');
	await page.getByRole('button', { name: 'Save channel' }).click();

	await expect(page.getByRole('status')).toHaveText('The channel is saved.');
	await expect(page.getByRole('table', { name: 'Your channels and sellers' }).getByRole('cell', { name: 'Booking.com', exact: true })).toBeVisible();
	const row = ladder.getByRole('row', { name: /Booking.com/ });
	await expect(row).toContainText('$134.40');
	await expect(row).toContainText('$24.19');
	await expect(row).toContainText('$110.21');
	await expect(row).toContainText('12% above');
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

	await page.getByRole('button', { name: 'Remove Booking.com' }).click();
	await page.getByRole('button', { name: 'Remove channel' }).click();
	await expect(page.getByRole('heading', { name: 'No channels yet' })).toBeVisible();
});

for (const width of [375, 744]) {
	test(`the screen and its panel do not scroll sideways at ${width}px`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await page.request.get('/api/test/login?email=owner@hotel.com');
		await page.goto('/prices/sales');
		await expect(page.getByRole('table', { name: 'Price for one night' })).toBeVisible();
		await page.getByRole('button', { name: 'Add channel or seller' }).click();
		await expect(page.getByLabel('Commission (%)')).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
	});
}

test('front desk and revenue do not get the tab, and the screen refuses them', async ({ page }) => {
	for (const email of ['mai@hotel.com', 'rita@hotel.com']) {
		await page.request.get(`/api/test/login?email=${email}`);
		await page.goto('/prices/sales');
		await expect(page.getByRole('heading', { name: 'You do not have access to this page.' })).toBeVisible();
		await expect(page.getByRole('heading', { name: 'Channels and sales', level: 1 })).toHaveCount(0);
	}
});
