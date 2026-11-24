import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

test('front desk sees what guests still owe today, and no empty refund list she cannot act on', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/payments');
	await expect(page.getByText('Still to collect')).toBeVisible();
	await expect(page.getByRole('link', { name: 'See who owes' })).toHaveAttribute('href', '/arrivals');
	await expect(page.getByRole('heading', { name: 'Refunds waiting' })).toHaveCount(0);
	await expect(page.getByText('What was taken today, and what guests still owe.')).toBeVisible();
});

test('a manager keeps the refund list even when it is empty, because refunds are theirs to decide', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/payments');
	await expect(page.getByRole('heading', { name: 'Refunds waiting' })).toBeVisible();
});
