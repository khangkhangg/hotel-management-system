import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

const invoice = (over: object) => ({
	id: 'i1', number: 1, status: 'issued', code: 'ABC123', guestName: 'Kara Smith', buyerName: 'Kara Smith',
	buyerTaxCode: '', buyerAddress: '', seller: { legalName: 'Sunrise Hotel Co., Ltd', taxCode: '0301234567', address: '12 Le Loi' },
	vatPercent: 8, currency: 'VND', lines: [{ description: 'Deluxe 2026-11-18', quantity: 2, amount: 2600, net: 2410, vat: 190 }],
	net: 2410, vat: 190, total: 2600, externalNumber: '000287', externalSeries: 'C26TAA', voidReason: '',
	issuedAt: '2026-11-22T10:00:00Z', replacedBy: 0, ...over,
});

test('a manager reopens a closed day only with a reason', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	const day = { day: '2026-11-25', currency: 'VND', total: 5000, expectedCash: 5000, paymentCount: 1, pendingRefunds: 0,
		byMethod: [{ method: 'cash', taken: 5000, refunded: 0, amount: 5000 }], byPerson: [{ name: 'Mai Tran', amount: 5000, count: 1 }],
		close: { closedAt: '2026-11-25T18:00:00Z', closedBy: 'Lan', expected: 5000, counted: 5000, note: '' } };
	let posted: unknown = null;
	await page.route(/\/api\/end-of-day\?/, (r) => r.fulfill({ json: day }));
	await page.route(/\/api\/end-of-day\/reopen$/, (r) => {
		posted = r.request().postDataJSON();
		return r.fulfill({ status: 204 });
	});
	await page.goto('/money/end-of-day');
	await page.getByRole('button', { name: 'Reopen day' }).click();
	const send = page.getByRole('dialog').getByRole('button', { name: 'Reopen day' });
	await expect(send).toBeDisabled();
	await page.getByLabel('Why reopen?').fill('Late card payment missing');
	await send.click();
	await expect.poll(() => posted).toMatchObject({ reason: 'Late card payment missing' });
});

test('a fixed invoice stays in the list and says what replaced it', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.route(/\/api\/invoices\?/, (r) =>
		r.fulfill({ json: [invoice({ id: 'i2', number: 2 }), invoice({ status: 'fixed', replacedBy: 2 })] })
	);
	await page.route(/\/api\/invoices\/i1$/, (r) => r.fulfill({ json: invoice({ status: 'fixed', replacedBy: 2 }) }));
	await page.goto('/money/invoices');
	await expect(page.getByRole('row', { name: /000001/ })).toContainText('Fixed');
	await page.getByRole('row', { name: /000001/ }).getByRole('button').first().click();
	await expect(page.getByText('Replaced by invoice 000002')).toBeVisible();
	await expect(page.getByRole('link', { name: 'Fix invoice' })).toHaveCount(0);
});

test('an invoice row opens a side panel with its facts and the fix action', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.route(/\/api\/invoices\?/, (r) => r.fulfill({ json: [invoice({})] }));
	await page.route(/\/api\/invoices\/i1$/, (r) => r.fulfill({ json: invoice({}) }));
	await page.goto('/money/invoices');
	await page.getByRole('row', { name: /000001/ }).getByRole('button').first().click();
	const panel = page.getByRole('dialog');
	await expect(panel).toContainText('Kara Smith');
	await expect(panel).toContainText('Total');
	await panel.getByRole('link', { name: 'Fix invoice' }).click();
	await expect(page).toHaveURL(/\/money\/invoices\/i1\/print/);
});

test('a manager fixes the buyer on an issued invoice', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	let posted: unknown = null;
	await page.route(/\/api\/invoices\/i1$/, (r) => r.fulfill({ json: invoice({}) }));
	await page.route(/\/api\/invoice-settings$/, (r) => r.fulfill({ json: { provider: 'sepay', vatPercent: 8 } }));
	await page.route(/\/api\/invoices\/i1\/fix$/, (r) => {
		posted = r.request().postDataJSON();
		return r.fulfill({ status: 201, json: { id: 'i2', number: 2 } });
	});
	await page.goto('/money/invoices/i1/print');
	await page.getByRole('button', { name: 'Fix invoice' }).click();
	const send = page.getByRole('button', { name: 'Send fixed invoice' });
	await page.getByLabel('Buyer name').fill('');
	await expect(send).toBeDisabled();
	await page.getByLabel('Buyer name').fill('Acme Travel');
	await send.click();
	await expect.poll(() => posted).toMatchObject({ buyerName: 'Acme Travel' });
});

for (const [path, api, title] of [
	['/money/payments', /\/api\/payments\?/, 'Payments'],
	['/money/end-of-day', /\/api\/end-of-day\?/, 'End of day'],
	['/money/invoices', /\/api\/invoices\?/, 'Invoices'],
	['/money/payouts', /\/api\/payouts/, 'Payouts'],
] as const) {
	test(`${title} says nothing was changed when it cannot load`, async ({ page }) => {
		await loginAs(page, 'mai@hotel.com');
		await page.route(api, (r) => r.fulfill({ status: 500, json: { error: { code: 'internal', message: 'Something went wrong on our side. Try again.' } } }));
		await page.goto(path);
		await expect(page.getByRole('button', { name: 'Try again' })).toBeVisible();
	});
}

test('Money tabs keep their order and nothing scrolls sideways on a phone', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 800 });
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/money/payments');
	const tabs = page.locator('.tabbar [role=tab]').filter({ hasNotText: 'Statements' }); // only there once a long stay exists
	await expect(tabs.nth(0)).toHaveText(/Payments/);
	await expect(tabs.nth(1)).toHaveText(/End of day/);
	await expect(tabs.nth(2)).toHaveText(/Invoices/);
	expect(await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth)).toBe(false);
});
