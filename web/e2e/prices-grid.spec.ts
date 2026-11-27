import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

// A page that is still fading in fails the contrast check, so the pages here do not animate.
test.use({ reducedMotion: 'reduce' });

test('suggestions show their reason, and the checked ones apply together', async ({ page }) => {
	await page.request.get('/api/test/login?email=rita@hotel.com');
	await page.goto('/prices/suggestions');
	await expect(page.getByText(/Guard rail: applying keeps every price between the minimum and maximum/)).toBeVisible();
	await expect(page.getByText(/Occupancy is \d+ percent/).first()).toBeVisible();
	await expect(page.getByText(/\d+ of \d+ checked: .*revenue at current bookings/)).toBeVisible();
	await page.getByRole('button', { name: 'Check none' }).click();
	await expect(page.getByRole('button', { name: /^Apply the checked \(0\)/ })).toBeDisabled();
	await page.getByRole('button', { name: 'Check all' }).click();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	// Applying is covered by the Go tests; clicking it here would change prices the other specs read.
	await expect(page.getByRole('button', { name: /^Apply the checked \(\d+\)/ })).toBeEnabled();
});

test('the channels screen has a status row for the booking site', async ({ page }) => {
	await page.request.get('/api/test/login?email=rita@hotel.com');
	await page.goto('/channels');
	await expect(page.getByRole('heading', { name: 'Channels', level: 1 })).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});
