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

const refusedRow = { id: 'i1', number: 0, status: 'refused', folioId: 'f1', code: 'ABC123', buyerName: 'Mai Pham', externalNumber: '', externalSeries: '', total: 20000, currency: 'VND', issuedAt: '2026-11-25T08:30:00Z' };

async function refusedList(page: import('@playwright/test').Page, answer: () => { status: number; json: unknown }) {
	const res = await page.request.get('/api/test/login?email=lan@hotel.com');
	expect(res.status()).toBe(204);
	let sent: unknown = null;
	let done = false;
	await page.route(/\/api\/invoices(\?.*)?$/, (r) => r.fulfill({ json: done ? [] : [refusedRow] }));
	await page.route(/\/api\/invoices\/i1$/, (r) =>
		r.fulfill({ json: { ...refusedRow, refusedReason: 'Tax code not found', buyerTaxCode: '0109876534', buyerAddress: '88 Nguyen Hue', seller: {}, lines: [], vatPercent: 8, net: 0, vat: 0, replacedBy: 0, voidReason: '' } })
	);
	await page.route(/\/api\/folios\/f1\/invoice$/, (r) => {
		sent = r.request().postDataJSON();
		const a = answer();
		done = a.status === 201;
		return r.fulfill(a);
	});
	await page.goto('/money/invoices');
	return () => sent;
}

test('F6: a refused invoice opens a panel with the answer, and Fix and send again sends the corrected buyer', async ({ page }) => {
	const sent = await refusedList(page, () => ({ status: 201, json: { id: 'i2', number: 7 } }));
	await page.getByRole('row', { name: /Mai Pham/ }).getByRole('button').first().click();
	const panel = page.getByRole('dialog');
	await expect(panel.getByText('Tax code not found')).toBeVisible(); // what the provider answered
	await expect(panel.getByLabel('Buyer tax code')).toHaveValue('0109876534'); // the form starts as the refused attempt
	await panel.getByLabel('Buyer tax code').fill('0109876543');
	await expect(panel.getByText('Sends an invoice for ₫20,000 to the provider again. If it accepts, it takes the next number and this attempt leaves the list.')).toBeVisible();
	await panel.getByRole('button', { name: 'Fix and send again' }).click();
	await expect.poll(sent).toMatchObject({ buyerName: 'Mai Pham', buyerTaxCode: '0109876543', buyerAddress: '88 Nguyen Hue' });
	await expect(panel).toBeHidden();
	await expect(page.getByRole('row', { name: /Mai Pham/ })).toHaveCount(0);
});

test('F6: when the provider refuses again the panel stays open with the answer and the typed values', async ({ page }) => {
	await refusedList(page, () => ({ status: 502, json: { error: { code: 'provider_refused', message: 'The invoice provider did not accept the invoice. Nothing was recorded.' } } }));
	await page.getByRole('row', { name: /Mai Pham/ }).getByRole('button').first().click();
	const panel = page.getByRole('dialog');
	await panel.getByLabel('Buyer tax code').fill('0109876543');
	await panel.getByRole('button', { name: 'Fix and send again' }).click();
	await expect(panel.getByRole('alert')).toContainText('The invoice provider did not accept the invoice.');
	await expect(panel.getByLabel('Buyer tax code')).toHaveValue('0109876543');
});
