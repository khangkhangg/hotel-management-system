import { expect, test, type Page } from '@playwright/test';
import { addDays, api, book, hotelToday, tickPolicies } from './auto-helpers.ts';

async function loginAs(page: Page, email: string) {
	expect((await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`)).status()).toBe(204);
}
const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);

async function bookGuest(page: Page, name: string, email: string, offset: number) {
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Arrival').fill(day(offset));
	await page.getByLabel('Departure').fill(day(offset + 2));
	await page.getByRole('button', { name: 'Show rooms' }).click();
	await page.getByRole('button', { name: 'Select room' }).first().click();
	await page.getByLabel('Full name').fill(name);
	await page.getByLabel('Email').fill(email);
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
	await tickPolicies(page);
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	await expect(page.getByRole('heading', { name: 'Your booking is confirmed' })).toBeVisible();
}

async function openGuest(page: Page, name: string) {
	await page.goto('/guests');
	await page.getByRole('searchbox', { name: 'Search by name, email or phone' }).fill(name);
	await page.getByRole('button', { name }).first().click();
	return page.getByRole('dialog', { name });
}

test('a guest note stops at 2000 characters and a long unbroken word does not widen the panel', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await bookGuest(page, 'Lena Longnote', 'lena.longnote@example.com', 172);
	await loginAs(page, 'mai@hotel.com');
	const panel = await openGuest(page, 'Lena Longnote');
	const field = panel.getByLabel('Add a note');
	await expect(field).toHaveAttribute('maxlength', '2000');
	await field.fill('x'.repeat(1700));
	await expect(panel.getByText('1700 of 2000')).toBeVisible();
	await panel.getByRole('button', { name: 'Save note' }).click();
	await expect(panel.locator('li', { hasText: 'xxxxxxxx' })).toBeVisible();
	const widths = await panel.evaluate((el) => {
		const body = el.querySelector('[data-panel-body], .body') ?? el;
		return { client: body.clientWidth, scroll: body.scrollWidth, dialog: el.scrollWidth, dialogClient: el.clientWidth };
	});
	expect(widths.scroll).toBeLessThanOrEqual(widths.client);
	expect(widths.dialog).toBeLessThanOrEqual(widths.dialogClient);
});

test('two guests who only share a phone number are not offered for merging', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	const panel = await openGuest(page, 'Ana Reyes');
	await expect(panel.getByRole('heading', { name: 'Ana Reyes' })).toBeVisible();
	await expect(panel.getByRole('region', { name: 'Possibly the same guest' })).toHaveCount(0);
});

test('a suggested merge says why the guests look alike', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await bookGuest(page, 'Reason Dup', 'reason.one@example.com', 182);
	await bookGuest(page, 'Reason Dup', 'reason.two@example.com', 192);
	await loginAs(page, 'mai@hotel.com');
	const panel = await openGuest(page, 'Reason Dup');
	await expect(panel.getByRole('region', { name: 'Possibly the same guest' }).getByText('Same name').first()).toBeVisible();
});

test('the panel footer keeps Book again alone, with merge and forget in their own group', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	const panel = await openGuest(page, 'Ana Reyes');
	const other = panel.getByRole('region', { name: 'Other actions' });
	await expect(other.getByRole('button', { name: 'Merge' })).toBeVisible();
	await expect(other.getByRole('button', { name: 'Forget guest' })).toBeVisible();
	await expect(panel.getByRole('button', { name: 'Book again' })).toBeVisible();
	// the footer is outside every labelled region
	await expect(panel.locator('footer').getByRole('button', { name: 'Forget guest' })).toHaveCount(0);
});

test('the guest list says how many guests it shows', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/guests');
	await expect(page.getByText(/^Showing \d+ guests?$/)).toBeVisible();
});

test('contact links in the panel are 44 px tall on a phone', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await loginAs(page, 'lan@hotel.com');
	const panel = await openGuest(page, 'Ana Reyes');
	const box = await panel.getByRole('link', { name: 'ana@example.com' }).boundingBox();
	expect(box!.height).toBeGreaterThanOrEqual(43.5);
	const stay = await panel.locator('.stays a').first().boundingBox();
	expect(stay!.height).toBeGreaterThanOrEqual(43.5);
});
