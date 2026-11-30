import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

// 30 days of one provider. The first day is a 12-digit amount (999,999,999,999 dong).
const days = Array.from({ length: 30 }, (_, i) => ({
	date: new Date(Date.UTC(2026, 10, 30 - i)).toISOString().slice(0, 10),
	provider: 'VNPay',
	currency: 'VND',
	payments: 2,
	gross: i === 0 ? 999_999_999_999 : 1_000_000,
	refunds: i === 0 ? 0 : 100_000,
	net: i === 0 ? 999_999_999_999 : 900_000
}));

async function open(page: Page) {
	await loginAs(page, 'mai@hotel.com');
	await page.route(/\/api\/payouts\?/, (r) => r.fulfill({ json: days }));
	await page.goto('/money/payouts');
}

test('payouts page 25 rows and the total covers all of them', async ({ page }) => {
	await open(page);
	const table = page.getByRole('table');
	await expect(table.getByRole('row')).toHaveCount(26); // header + 25
	await expect(page.getByText('Showing 25 of 30')).toBeVisible();
	// 999,999,999,999 + 29 x 900,000 = 1,000,026,099,999
	await expect(page.getByText('Net for these dates: ₫1,000,026,099,999')).toBeVisible();
	await expect(page.getByText('Taken ₫1,000,028,999,999')).toBeVisible();
	await page.getByRole('button', { name: 'Show more' }).click();
	await expect(table.getByRole('row')).toHaveCount(31);
	await expect(page.getByRole('button', { name: 'Show more' })).toHaveCount(0);
});

for (const width of [390, 744]) {
	test(`payouts with a 12-digit amount never scrolls sideways at ${width}`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await open(page);
		await expect(page.locator('td:visible', { hasText: '₫999,999,999,999' }).first()).toBeVisible();
		const sideways = await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth);
		expect(sideways).toBe(false);
		// The table itself fits too: on a phone the rows stack, on a tablet the columns fit.
		const inner = await page.evaluate(() => [...document.querySelectorAll('main *')].filter((e) => !e.closest('nav') && e.clientWidth > 4 && e.scrollWidth > e.clientWidth + 1 && getComputedStyle(e).overflowX !== 'visible').length);
		expect(inner).toBe(0);
	});
}
