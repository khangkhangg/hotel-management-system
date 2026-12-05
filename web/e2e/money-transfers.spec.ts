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

test('the desk adds a bank transfer it is waiting for and reads what it does before saving', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	const stay = { id: 's1', reservationId: 'r1', code: 'ABC123', status: 'checked_in', guestName: 'Ana Reyes', roomId: null, roomTypeId: 't', roomTypeName: 'Deluxe', from: '2026-11-20', to: '2026-12-31', adults: 1, children: 0, total: 900000000000, currency: 'VND', source: 'direct', balance: 205000 };
	await page.route(/\/api\/payments\?/, (r) => r.fulfill({ json: { payments: [], pendingRefunds: [], totals: {} } }));
	await page.route(/\/api\/calendar\?/, (r) => r.fulfill({ json: { rooms: [], stays: [stay] } }));
	await page.route(/\/api\/expected-transfers$/, (r) => r.fulfill({ json: [] }));
	let posted: unknown = null;
	await page.route(/\/api\/reservations\/r1\/expected-transfer$/, (r) => {
		posted = r.request().postDataJSON();
		return r.fulfill({ status: 201, json: { id: 't9' } });
	});
	await page.goto('/money/payments');
	await page.getByRole('button', { name: 'Expect a transfer' }).click();
	const panel = page.getByRole('dialog', { name: 'Expected bank transfer' });
	await expect(panel.getByLabel('Amount')).toHaveValue('205,000'); // starts as what the guest still owes
	const add = panel.getByRole('button', { name: 'Add expected transfer' });
	await expect(add).toBeDisabled();
	await expect(panel.getByText('Enter the reference the guest will put in the transfer.')).toBeVisible(); // a disabled button says why
	await panel.getByLabel('Reference').fill('BK-4821');
	await expect(panel.getByText(/A payment with BK-4821 in its note settles ₫205,000 for Ana Reyes\. Nothing is taken until then\./)).toBeVisible();
	await add.click();
	await expect.poll(() => posted).toMatchObject({ amount: 205000, reference: 'BK-4821' });
	expect(posted).toHaveProperty('due', expect.stringMatching(/^\d{4}-\d\d-\d\d$/));
	await expect(panel).toBeHidden();
});
