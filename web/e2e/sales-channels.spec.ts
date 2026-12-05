import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { api } from './auto-helpers';

// A page that is still fading in fails the contrast check, so the pages here do not animate.
test.use({ reducedMotion: 'reduce' });

test('an owner adds a channel, sees its effect before saving, then finds it on the price ladder', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	// Other specs add sellers, and this one starts from none.
	for (const c of (await api<{ id: string }[]>(page, 'GET', '/api/sales-channels')).body) expect((await api(page, 'DELETE', `/api/sales-channels/${c.id}`)).status).toBe(204);
	await page.goto('/prices/sales');
	// Other specs add rate plans, so the Deluxe plan the seed made is chosen, not whichever comes first.
	await page.getByLabel('Rate plan').selectOption({ label: 'Deluxe · Flexible' });
	await expect(page.getByRole('heading', { name: 'Channels and sales', level: 1 })).toBeVisible();
	await expect(page.getByRole('tab', { name: 'Channels and sales' })).toHaveAttribute('aria-selected', 'true');

	// The ladder starts with the own website: the Deluxe plan sells at ₫12,000 a night.
	const ladder = page.getByRole('table', { name: 'Price for one night' });
	await expect(ladder.getByRole('row', { name: /Own website/ })).toContainText('₫12,000');
	await expect(page.getByRole('heading', { name: 'No channels yet' })).toBeVisible();

	await page.getByRole('button', { name: 'Add channel or seller' }).click();
	await page.getByLabel('Name', { exact: true }).fill('Booking.com');
	await page.getByLabel('Added to your price (%)').fill('12');
	await page.getByLabel('Commission (%)').fill('18');
	// 12% on ₫12,000 is ₫13,440, 18% of that is ₫2,419 (rounded), so the hotel keeps ₫11,021.
	const effect = page.getByRole('region', { name: 'Effect on one night' });
	await expect(effect).toContainText('₫13,440');
	await expect(effect).toContainText('₫2,419');
	await expect(effect).toContainText('₫11,021');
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
	await expect(row).toContainText('₫13,440');
	await expect(row).toContainText('₫2,419');
	await expect(row).toContainText('₫11,021');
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
		// Other specs add rate plans, so the Deluxe plan the seed made is chosen, not whichever comes first.
		await page.getByLabel('Rate plan').selectOption({ label: 'Deluxe · Flexible' });
		await expect(page.getByRole('table', { name: 'Price for one night' })).toBeVisible();
		await page.getByRole('button', { name: 'Add channel or seller' }).click();
		await expect(page.getByLabel('Commission (%)')).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
	});
}

test('front desk and revenue do not get the tab, and the screen refuses them', async ({ page }) => {
	for (const email of ['daniel@hotel.com', 'rita@hotel.com']) {
		await page.request.get(`/api/test/login?email=${email}`);
		await page.goto('/prices/sales');
		await expect(page.getByRole('heading', { name: /^You cannot open / })).toBeVisible();
		await expect(page.getByRole('heading', { name: 'Channels and sales', level: 1, exact: true })).toHaveCount(0);
	}
});
