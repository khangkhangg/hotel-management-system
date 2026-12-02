import { expect, test, type Page } from '@playwright/test';
import { addDays, api, book, hotelToday, tickPolicies } from './auto-helpers.ts';

const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);

async function loginAs(page: Page, email: string) {
	expect((await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`)).status()).toBe(204);
}

// Each spec books its own guests, far ahead, so the shared sample guests stay untouched.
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
	await page.getByRole('button', { name }).click();
	return page.getByRole('dialog', { name });
}

test('a note keeps who wrote it and when', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await bookGuest(page, 'Nora Notes', 'nora.notes@example.com', 170);
	const panel = await openGuest(page, 'Nora Notes');
	await panel.getByLabel('Add a note').fill('Likes tea at arrival');
	await panel.getByRole('button', { name: 'Save note' }).click();
	const note = panel.locator('li', { hasText: 'Likes tea at arrival' });
	await expect(note).toContainText(/20\d\d/);
	await expect(note).toContainText(/, \w+/);
});

test('a possible same guest is offered for merging, and the merge can be undone', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await bookGuest(page, 'Dora Dup', 'dora.one@example.com', 180);
	await bookGuest(page, 'dora dup', 'dora.two@example.com', 190);
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/guests');
	await page.getByRole('searchbox', { name: 'Search by name, email or phone' }).fill('Dora Dup');
	await page.getByRole('button', { name: 'Dora Dup' }).first().click();
	const panel = page.getByRole('dialog', { name: /dora dup/i });
	await panel.getByText('Possibly the same guest').scrollIntoViewIfNeeded();
	await panel.locator('li', { hasText: /dora dup/i }).getByRole('button', { name: 'Merge' }).click();
	const ask = page.getByRole('dialog', { name: /Merge a duplicate into/ });
	await ask.getByRole('button', { name: 'Merge' }).click();
	// Leaving the page before the dialog closes cancels the merge.
	await expect(ask).toBeHidden();
	const kept = await openGuest(page, 'Dora Dup');
	await expect(kept.locator('.stays li')).toHaveCount(2);
	await kept.getByRole('button', { name: 'Undo merge' }).click();
	await expect(kept.getByRole('button', { name: 'Undo merge' })).toHaveCount(0);
	await page.goto('/guests');
	// The list shows 50 guests by name, and the demo data fills it, so search for the pair.
	await page.getByRole('searchbox', { name: 'Search by name, email or phone' }).fill('Dora Dup');
	await expect(page.getByRole('button', { name: /dora dup/i })).toHaveCount(2);
});

test('the guest list filters to the guests arriving soon', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/guests');
	await page.getByRole('button', { name: 'Arriving in 30 days' }).click();
	await expect(page.getByRole('button', { name: 'Arriving in 30 days' })).toHaveAttribute('aria-pressed', 'true');
	await expect(page.getByRole('button', { name: 'Ben Carter' })).toBeVisible();
});

test('a full guest list offers more guests, and the merge picker searches the server', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	// A fresh hotel has only a few guests, so add stays until the list is past one page.
	const today = await hotelToday(page);
	const have = (await api<unknown[]>(page, 'GET', '/api/guests?limit=200')).body.length;
	for (let i = have; i < 52; i++) await book(page, `Page Filler ${i}`, addDays(today, 100 + i), addDays(today, 101 + i));
	await page.goto('/guests');
	const rows = page.locator('tbody tr');
	await expect(rows).toHaveCount(50);
	await page.getByRole('button', { name: 'Load more guests' }).click();
	await expect(async () => expect(await rows.count()).toBeGreaterThan(50)).toPass();
	const panel = await openGuest(page, 'Nora Notes');
	await panel.getByRole('button', { name: 'Merge' }).first().click();
	const ask = page.getByRole('dialog', { name: /Merge a duplicate into/ });
	await ask.getByRole('searchbox', { name: 'Find the duplicate by name, email or phone' }).fill('Dora Dup');
	await expect(ask.getByLabel('Duplicate guest')).toContainText('Dora Dup');
});
