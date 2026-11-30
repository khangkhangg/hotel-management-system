import { readFileSync } from 'node:fs';
import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

const rows = [
	{ date: '2026-11-23', provider: 'VNPay', currency: 'VND', payments: 3, gross: 5_000_000, refunds: 500_000, net: 4_500_000, imported: true, fees: 90_000, stillToCome: 4_410_000, late: 4_410_000 },
	{ date: '2026-11-22', provider: 'VNPay', currency: 'VND', payments: 1, gross: 1_000_000, refunds: 0, net: 1_000_000, imported: false, fees: 0, stillToCome: 0, late: 0 }
];
const bills = [{ provider: 'Booking.com', currency: 'VND', reference: 'inv_oct', amount: 12_300_000, dueOn: '2026-11-15', paidOn: null, late: true }];

async function open(page: Page, data = rows) {
	await loginAs(page, 'mai@hotel.com');
	await page.route(/\/api\/payouts\?/, (r) => r.fulfill({ json: data }));
	await page.route(/\/api\/payouts\/bills\?/, (r) => r.fulfill({ json: bills }));
	await page.goto('/money/payouts');
}

test('F15: payouts show fees, still to come and late, and say when a day has no report', async ({ page }) => {
	await open(page);
	const table = page.getByRole('table', { name: 'Payouts' });
	for (const head of ['Fees', 'Still to come', 'Late']) await expect(table.getByRole('columnheader', { name: head })).toBeVisible();
	await expect(table.getByRole('row').nth(1)).toContainText('₫90,000');
	await expect(table.getByRole('row').nth(1)).toContainText('₫4,410,000');
	await expect(page.getByText('Late: ₫4,410,000 was due and has not reached the bank.')).toBeVisible();
	await expect(page.getByText(/No settlement report imported for 1 of these days/)).toBeVisible();
});

test('F15: commission bills sit under the payouts with the late one marked', async ({ page }) => {
	await open(page);
	const list = page.getByRole('table', { name: 'Commission bills' });
	await expect(list).toContainText('Booking.com');
	await expect(list).toContainText('₫12,300,000');
	await expect(list.getByText('Late')).toBeVisible();
});

test('F15: export saves a file with every row', async ({ page }) => {
	await open(page);
	const download = page.waitForEvent('download');
	await page.getByRole('button', { name: 'Export' }).click();
	const file = await download;
	expect(file.suggestedFilename()).toBe(`payouts-${await page.getByLabel('From', { exact: true }).inputValue()}-to-${await page.getByLabel('To', { exact: true }).inputValue()}.csv`);
	const text = readFileSync((await file.path())!, 'utf8');
	expect(text).toContain('2026-11-23,VNPay,VND,5000000,500000,4500000,90000,4410000,4410000');
	expect(text).toContain('2026-11-22,VNPay,VND,1000000,0,1000000,,,');
});

for (const width of [390, 744, 1280]) {
	test(`F15: payouts with settlement columns fit at ${width}`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await open(page);
		await expect(page.getByRole('table', { name: 'Payouts' })).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth)).toBe(false);
	});
}
