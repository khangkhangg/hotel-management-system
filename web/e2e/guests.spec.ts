import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

test('the guest search has focus on arrival, so the desk can type a name at once', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/guests');
	await expect(page.getByRole('searchbox', { name: 'Search by name, email or phone' })).toBeFocused();
});

test('a guest panel gives contact links and starts a new booking for the same guest', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/guests');
	await page.getByRole('button', { name: 'Ben Carter' }).click();
	const panel = page.getByRole('dialog', { name: 'Ben Carter' });
	await expect(panel.getByRole('link', { name: 'ben@example.com' })).toHaveAttribute('href', 'mailto:ben@example.com');
	await expect(panel.getByRole('link', { name: /\+84 90 000 0000/ })).toHaveAttribute('href', /^tel:/);
	await panel.getByRole('button', { name: 'Book again' }).click();
	const dialog = page.getByRole('dialog', { name: 'New booking' });
	await expect(dialog.getByLabel('Guest name')).toHaveValue('Ben Carter');
	await expect(dialog.getByLabel('Email')).toHaveValue('ben@example.com');
});
