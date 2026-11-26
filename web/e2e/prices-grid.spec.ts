import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

// A page that is still fading in fails the contrast check, so the pages here do not animate.
test.use({ reducedMotion: 'reduce' });

test('a revenue manager picks nights on the grid and sees the effect before saving', async ({ page }) => {
	await page.request.get('/api/test/login?email=rita@hotel.com');
	await page.goto('/rates/grid');
	await expect(page.getByRole('heading', { name: 'Price grid', level: 1 })).toBeVisible();
	const edit = page.getByRole('button', { name: 'Edit prices' });
	await expect(edit).toBeDisabled();

	// Two nights of the first room type: a click, then shift and click.
	const cells = page.getByRole('button', { name: /^Deluxe, .*\$\d+/ });
	const was = ((await cells.nth(1).getAttribute('aria-label')) ?? '').match(/\$([\d.]+)/)![1];
	await cells.nth(1).click();
	await cells.nth(3).click({ modifiers: ['Shift'] });
	await expect(page.getByRole('status').filter({ hasText: '3 selected' })).toBeVisible();

	await edit.click();
	const dialog = page.getByRole('dialog');
	// The first line of the panel is the effect.
	await expect(dialog.getByRole('status').first()).toContainText('3 nights x Deluxe: type a price to see the effect.');
	await dialog.getByLabel('Price per night').fill('150');
	await expect(dialog.getByRole('status').first()).toContainText(/3 nights x Deluxe: \$\d+ to \$150, .*revenue at current bookings/);
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	await dialog.getByRole('button', { name: 'Save 3 nights' }).click();

	await expect(page.getByText('Prices changed on 3 nights.')).toBeVisible();
	// Put the price back so the other specs find the demo data as they expect.
	await cells.nth(1).click();
	await cells.nth(3).click({ modifiers: ['Shift'] });
	await edit.click();
	await dialog.getByLabel('Price per night').fill(was);
	await dialog.getByRole('button', { name: 'Save 3 nights' }).click();
	await expect(page.getByRole('button', { name: new RegExp(`^Deluxe, .*: \\$${was}, `) }).first()).toBeVisible();
});

test('one room type at a time: picking in another row starts a new selection', async ({ page }) => {
	await page.request.get('/api/test/login?email=rita@hotel.com');
	await page.goto('/rates/grid');
	await page.getByRole('button', { name: /^Deluxe, .*\$\d+/ }).first().click();
	await page.getByRole('button', { name: /^Suite, .*\$\d+/ }).first().click();
	await expect(page.getByRole('status').filter({ hasText: '1 selected' })).toBeVisible();
});

test('the grid tab has no second Grid and Suggestions switch under the tab bar', async ({ page }) => {
	await page.request.get('/api/test/login?email=rita@hotel.com');
	await page.goto('/prices/grid');
	await expect(page.getByRole('button', { name: /^Deluxe, .*\$\d+/ }).first()).toBeVisible();
	await expect(page.getByText(/^Suggestions \(\d+\)$/)).toHaveCount(0);
});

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
