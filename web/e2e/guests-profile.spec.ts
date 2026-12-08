import { expect, test, type Page } from '@playwright/test';
import { pickStay, selectRoom, tickPolicies } from './auto-helpers.ts';

const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);

async function loginAs(page: Page, email: string) {
	expect((await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`)).status()).toBe(204);
}

// Each spec books its own guests, far ahead, so the shared sample guests stay untouched.
async function bookGuest(page: Page, name: string, email: string, offset: number) {
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');
	await pickStay(page, day(offset), day(offset + 2));
	await selectRoom(page);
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
	await page.getByRole('button', { name }).click();
	return page.getByRole('dialog', { name });
}

test('the front desk can read a guest but cannot merge or forget one', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	const panel = await openGuest(page, 'Ben Carter');
	await expect(panel.getByRole('button', { name: 'Book again' })).toBeVisible();
	await expect(panel.getByRole('button', { name: 'Forget guest' })).toHaveCount(0);
	await expect(panel.getByRole('button', { name: 'Merge' })).toHaveCount(0);
});

test('forgetting a guest asks first, keeps the stay and removes the name and contact', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await bookGuest(page, 'Zed Forgetme', 'zed.forgetme@example.com', 190);
	await loginAs(page, 'mai@hotel.com');
	let panel = await openGuest(page, 'Zed Forgetme');
	await panel.getByRole('button', { name: 'Forget guest' }).click();
	const ask = page.getByRole('dialog', { name: 'Forget Zed Forgetme?' });
	await expect(ask).toContainText('You cannot undo it');
	await ask.getByRole('button', { name: 'Keep' }).click();
	await expect(page.getByRole('dialog', { name: 'Forget Zed Forgetme?' })).toBeHidden();
	await expect(panel).toContainText('zed.forgetme@example.com');

	await panel.getByRole('button', { name: 'Forget guest' }).click();
	// Wait for the answer: opening /guests at once would cancel the request half way, and the guest would stay as it was.
	await Promise.all([page.waitForResponse((r) => r.url().endsWith('/forget') && r.status() === 204), page.getByRole('dialog', { name: 'Forget Zed Forgetme?' }).getByRole('button', { name: 'Forget guest' }).click()]);
	await page.getByRole('searchbox', { name: 'Search by name, email or phone' }).fill('Former guest');
	panel = await openGuest(page, 'Former guest');
	await expect(panel).not.toContainText('zed.forgetme@example.com');
	await expect(panel.locator('.stays li')).toHaveCount(1);
});

test('merging a duplicate moves its stay onto the kept guest', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	// The merge list shows the first 50 guests by name, and the demo data fills it, so these names sort early.
	await bookGuest(page, 'Aaron Keep', 'aaron.keep@example.com', 150);
	await bookGuest(page, 'A. Keep', 'a.keep@example.com', 160);
	await loginAs(page, 'mai@hotel.com');
	const panel = await openGuest(page, 'Aaron Keep');
	await panel.getByRole('button', { name: 'Merge' }).click();
	const ask = page.getByRole('dialog', { name: 'Merge a duplicate into Aaron Keep' });
	await expect(ask.getByRole('button', { name: 'Merge' })).toBeDisabled();
	await expect(ask.getByRole('button', { name: 'Cancel' })).toBeVisible();
	await ask.getByLabel('Duplicate guest').selectOption({ label: 'A. Keep' });
	await ask.getByRole('button', { name: 'Merge' }).click();
	// Leaving the page before the dialog closes cancels the merge.
	await expect(ask).toBeHidden();
	const kept = await openGuest(page, 'Aaron Keep');
	await expect(kept.locator('.stays li')).toHaveCount(2);
});

test('housekeeping and revenue cannot open Guests', async ({ page }) => {
	await loginAs(page, 'tuan@hotel.com');
	expect((await page.request.get('/api/guests')).status()).toBe(403);
	await loginAs(page, 'rita@hotel.com');
	const read = await page.request.get('/api/guests?q=Ben');
	const body = await read.text();
	expect(body).not.toContain('ben@example.com');
});

test('the desk saves care needs and consent, and the panel shows the registration state', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await bookGuest(page, 'Cara Needs', 'cara.needs@example.com', 170);
	await loginAs(page, 'lan@hotel.com');
	const panel = await openGuest(page, 'Cara Needs');
	await expect(panel).toContainText('No registration yet');
	await panel.getByLabel('Care needs').fill('Feather-free pillows');
	await panel.getByRole('switch', { name: 'Marketing messages' }).click();
	await panel.getByRole('button', { name: 'Save care and consent' }).click();
	await expect(panel.getByLabel('Care needs')).toHaveValue('Feather-free pillows');
	await expect(panel.getByRole('switch', { name: 'Marketing messages' })).toHaveAttribute('aria-checked', 'true');
});

test('the owner sets how many days ID photos are kept', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/guests');
	await page.getByRole('button', { name: 'Guest data' }).click();
	const days = page.getByLabel('Days to keep ID photos after check-out');
	await expect(days).toHaveValue('30');
	await days.fill('');
	await page.getByRole('button', { name: 'Save days' }).click();
	await expect(page.getByRole('alert')).toContainText('0 to 365');
	await days.fill('30');
	await page.getByRole('button', { name: 'Save days' }).click();
	await expect(page.getByText('Days saved')).toBeVisible();
});

