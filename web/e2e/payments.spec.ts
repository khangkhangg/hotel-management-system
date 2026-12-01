import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

test('front desk sees what guests still owe today, and no empty refund list she cannot act on', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/payments');
	await expect(page.getByText('Still to collect')).toBeVisible();
	await expect(page.getByRole('link', { name: 'See who owes' })).toHaveAttribute('href', '/today');
	await expect(page.getByRole('heading', { name: 'Refunds waiting' })).toHaveCount(0);
	await expect(page.getByText('What was taken today, and what guests still owe.')).toBeVisible();
});

test('a manager keeps the refund list even when it is empty, because refunds are theirs to decide', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/payments');
	await expect(page.getByRole('heading', { name: 'Refunds waiting' })).toBeVisible();
});

test('the desk can look at several days, for a cash-up that crosses midnight', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/payments');
	await expect(page.getByText('Taken today', { exact: true })).toBeVisible();
	const from = page.getByLabel('From');
	const today = await from.inputValue();
	const earlier = new Date(Date.parse(today) - 2 * 86400000).toISOString().slice(0, 10);
	await from.fill(earlier);
	await expect(page.getByText('Taken today', { exact: true })).toHaveCount(0);
	await expect(page.getByText(/^Taken [A-Z][a-z]{2} \d+/)).toBeVisible();
	await expect(page.getByText(/the period before/)).toBeVisible();
	// Who owes is a question about today, so it goes away with the range.
	await expect(page.getByText('Still to collect')).toHaveCount(0);
});

test('each payment says who took it', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.route(/\/api\/payments\?/, (r) =>
		r.fulfill({
			json: { payments: [{ id: 'p1', reservationId: 'r1', code: 'ABC123', guestName: 'Ana Reyes', method: 'cash', amount: 5000, status: 'paid', currency: 'USD', createdAt: '2026-11-25T08:30:00Z', takenBy: 'Mai Tran' }], pendingRefunds: [], totals: { cash: 5000 } }
		})
	);
	await page.goto('/payments');
	const row = page.getByRole('row', { name: /Ana Reyes/ });
	await expect(row).toContainText('Mai Tran');
	await expect(page.getByText(/1 payment ·/)).toBeVisible();
});

test('the method tiles say which days they cover, not "today", when the range is wider', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.route(/\/api\/payments\?/, (r) => r.fulfill({ json: { payments: [], pendingRefunds: [], totals: { cash: 5000 } } }));
	await page.goto('/payments');
	await expect(page.getByText('today', { exact: true })).toBeVisible();
	const from = page.getByLabel('From');
	const today = await from.inputValue();
	await from.fill(new Date(Date.parse(today) - 86400000).toISOString().slice(0, 10));
	await expect(page.getByText('today', { exact: true })).toHaveCount(0);
});

test('for a manager the refunds waiting come before the money taken, because they are the decision', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/payments');
	const refunds = await page.getByRole('heading', { name: 'Refunds waiting' }).boundingBox();
	const taken = await page.getByText('Taken today', { exact: true }).boundingBox();
	expect(refunds!.y).toBeLessThan(taken!.y);
});

test('on a tablet the From and To days sit side by side and nothing scrolls sideways', async ({ page }) => {
	await page.setViewportSize({ width: 768, height: 1000 });
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/payments');
	// The screen slides in, so two boxes measured one after the other differ until it has stopped.
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => undefined))));
	const from = await page.getByLabel('From').boundingBox();
	const to = await page.getByLabel('To', { exact: true }).boundingBox();
	expect(Math.abs(from!.y - to!.y)).toBeLessThan(2);
	const wide = await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth);
	expect(wide).toBe(false);
});

test('the desk can withdraw a refund request she made, and no one elses', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	const refund = (id: string, mine: boolean) => ({ id, reservationId: 'r1', code: 'ABC123', guestName: id === 'f1' ? 'Ana Reyes' : 'Bo Chen', amount: 900, reason: 'x', currency: 'USD', mine });
	await page.route(/\/api\/payments\?/, (r) => r.fulfill({ json: { payments: [], pendingRefunds: [refund('f1', true), refund('f2', false)], totals: {} } }));
	let withdrawn = '';
	await page.route(/\/api\/refunds\/\w+\/withdraw$/, (r) => {
		withdrawn = r.request().url();
		return r.fulfill({ status: 204 });
	});
	await page.goto('/payments');
	await expect(page.getByRole('button', { name: 'Withdraw' })).toHaveCount(1);
	await page.getByRole('button', { name: 'Withdraw' }).click();
	await expect.poll(() => withdrawn).toMatch(/refunds\/f1\/withdraw/);
});

test('the desk takes a payment for a guest who still owes, from the Payments tab', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	const stay = { id: 's1', reservationId: 'r1', code: 'ABC123', status: 'checked_in', guestName: 'Ana Reyes', roomId: null, roomTypeId: 't', roomTypeName: 'Deluxe', from: '2026-11-20', to: '2026-12-31', adults: 1, children: 0, total: 9000, currency: 'USD', source: 'direct', balance: 5000 };
	await page.route(/\/api\/calendar\?/, (r) => r.fulfill({ json: { rooms: [], stays: [stay] } }));
	await page.route(/\/api\/reservations\/r1\/folio$/, (r) => r.fulfill({ json: { folioId: 'f1', currency: 'USD', lines: [], payments: [], total: 9000, paid: 4000, refunded: 0, balance: 5000 } }));
	let posted: unknown = null;
	await page.route(/\/api\/folios\/f1\/payments$/, (r) => {
		posted = r.request().postDataJSON();
		return r.fulfill({ status: 201, json: { id: 'p9' } });
	});
	await page.goto('/payments');
	await page.getByRole('button', { name: 'Take payment' }).click();
	const dialog = page.getByRole('dialog', { name: 'Take payment' });
	await expect(dialog.getByLabel('Amount')).toHaveValue('50.00');
	await dialog.getByRole('button', { name: 'Bank transfer' }).click();
	await dialog.getByRole('button', { name: 'Take payment' }).click();
	await expect.poll(() => posted).toMatchObject({ method: 'bank_transfer', amount: 5000 });
});
