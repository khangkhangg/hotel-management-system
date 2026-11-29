import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

test('F5: the desk sees the transfers it waits for and the way back of each refund', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.route(/\/api\/expected-transfers$/, (r) =>
		r.fulfill({ json: [{ id: 't1', reservationId: 'r1', amount: 10000, reference: 'BK-4821', due: '2026-11-26', status: 'waiting' }, { id: 't2', reservationId: 'r2', amount: 5000, reference: 'BK-1000', due: '2026-11-20', status: 'expired' }] })
	);
	await page.route(/\/api\/payments\?/, (r) =>
		r.fulfill({ json: { payments: [], totals: {}, pendingRefunds: [{ id: 'f1', reservationId: 'r1', code: 'ABC123', guestName: 'Ana Reyes', amount: 3000, reason: 'Guest unhappy', currency: 'VND', mine: false, method: 'bank_transfer' }] } })
	);
	await page.goto('/money/payments');
	await expect(page.getByRole('heading', { name: 'Waiting for money' })).toBeVisible();
	const row = page.getByRole('row', { name: /BK-4821/ });
	await expect(row).toContainText('Waiting');
	await expect(page.getByRole('row', { name: /BK-1000/ })).toContainText('Expired');
	await expect(page.getByRole('row', { name: /Ana Reyes/ })).toContainText('Bank transfer');
});
