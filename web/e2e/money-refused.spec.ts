import { expect, test } from '@playwright/test';

test('F6: an invoice the provider refused is listed without a number', async ({ page }) => {
	const res = await page.request.get('/api/test/login?email=lan@hotel.com');
	expect(res.status()).toBe(204);
	await page.route(/\/api\/invoices(\?.*)?$/, (r) =>
		r.fulfill({ json: [{ id: 'i1', number: 0, status: 'refused', code: 'ABC123', buyerName: 'Mai Pham', externalNumber: '', externalSeries: '', total: 20000, currency: 'VND', issuedAt: '2026-11-25T08:30:00Z' }] })
	);
	await page.goto('/money/invoices');
	const row = page.getByRole('row', { name: /Mai Pham/ });
	await expect(row).toContainText('Refused');
	await expect(row).not.toContainText('000000');
});
