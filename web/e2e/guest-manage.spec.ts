import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { tickPolicies } from './auto-helpers.ts';

const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);

// Books a pay-at-the-hotel stay, asks for the emailed link and opens it.
async function openManage(page: Page, name: string) {
	const email = `${name.toLowerCase().replace(/\W/g, '')}@example.com`;
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');
	const change = page.getByRole('button', { name: /Change$/ });
	if (await change.isVisible()) await change.click();
	await page.getByLabel('Arrival').fill(day(10));
	await page.getByLabel('Departure').fill(day(12));
	await page.getByRole('button', { name: 'Show rooms' }).click();
	await page.getByRole('button', { name: 'Select room' }).first().click();
	await page.getByLabel('Full name').fill(name);
	await page.getByLabel('Email').fill(email);
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
	await tickPolicies(page);
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	const code = (await page.getByText('Booking code').locator('strong').textContent()) ?? '';
	await page.goto('/book/main-hotel/manage');
	await page.getByLabel('Booking code').fill(code);
	await page.getByLabel('Email').fill(email);
	await page.getByRole('button', { name: 'Send me the link' }).click();
	await expect(page.getByText(/we have sent a link/i)).toBeVisible();
	const link = await (await page.request.get(`/api/test/last-link?email=${email}`)).text();
	await page.goto(link);
	return { code, link };
}

test.beforeEach(async ({ page }) => {
	expect((await page.request.get('/api/test/clear-limits')).status()).toBe(204);
});

test('the manage page wears the hotel layout, with dates guests can read and a way back', async ({ page }) => {
	const { code } = await openManage(page, 'Greta Lund');
	await expect(page.getByText(code).first()).toBeVisible();
	await expect(page.locator('header').getByText('Main hotel')).toBeVisible();
	await expect(page.locator('header select')).toBeVisible();
	await expect(page.getByRole('link', { name: 'Back to the hotel' })).toHaveAttribute('href', '/book/main-hotel');
	await expect(page.locator('main')).not.toContainText(/\d{4}-\d{2}-\d{2}/);
	await expect(page.getByRole('button', { name: 'Cancel booking' })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Change dates' })).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});

test('the manage page changes language and reads right to left in Arabic', async ({ page }) => {
	await openManage(page, 'Omar Saad');
	await page.locator('header select').selectOption('ar');
	await expect(page.locator('html')).toHaveAttribute('dir', 'rtl');
	await expect(page.getByRole('link', { name: 'Back to the hotel' })).toHaveCount(0);
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});

test('a bank transfer hold counts down on the manage page and the guest can ask for the mail again', async ({ page }) => {
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');
	const change = page.getByRole('button', { name: /Change$/ });
	if (await change.isVisible()) await change.click();
	await page.getByLabel('Arrival').fill(day(14));
	await page.getByLabel('Departure').fill(day(15));
	await page.getByRole('button', { name: 'Show rooms' }).click();
	await page.getByRole('button', { name: 'Select room' }).first().click();
	await page.getByLabel('Full name').fill('Ines Costa');
	await page.getByLabel('Email').fill('inescosta@example.com');
	await page.getByRole('radio', { name: /Bank transfer/ }).check();
	await tickPolicies(page);
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	const code = (await page.getByText('Booking code').locator('strong').textContent()) ?? '';
	await page.goto('/book/main-hotel/manage');
	await page.getByLabel('Booking code').fill(code);
	await page.getByLabel('Email').fill('inescosta@example.com');
	await page.getByRole('button', { name: 'Send me the link' }).click();
	await expect(page.getByText(/we have sent a link/i)).toBeVisible();
	await page.goto(await (await page.request.get('/api/test/last-link?email=inescosta@example.com')).text());
	await expect(page.locator('[data-part="countdown"]')).toContainText(/\d+ h|\d+ min/);
	await page.getByRole('button', { name: 'Send the confirmation again' }).click();
	await expect(page.getByRole('status').filter({ hasText: /sent/i })).toBeVisible();
});
