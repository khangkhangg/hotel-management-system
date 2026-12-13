import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

const day = { day: '2026-11-25', currency: 'VND', total: 0, expectedCash: 20000, float: 20000, paymentCount: 0, pendingRefunds: 0, byMethod: [], byPerson: [], close: null };

test('F14: a blind shift count shows the expected cash only after it is saved, and the history lists it', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	const rows: object[] = [];
	let posted: unknown = null;
	await page.route(/\/api\/end-of-day\?/, (r) => r.fulfill({ json: day }));
	await page.route(/\/api\/end-of-day\/shift-counts$/, (r) => r.fulfill({ json: rows }));
	await page.route(/\/api\/end-of-day\/shift-count$/, (r) => {
		posted = r.request().postDataJSON();
		const row = { day: '2026-11-25', shift: '06:00', opening: 20000, expected: 25000, counted: 24000, note: 'Short change', countedBy: 'Lan' };
		rows.push(row);
		return r.fulfill({ status: 201, json: row });
	});
	await page.goto('/money/end-of-day');
	const section = page.locator('section', { has: page.getByRole('heading', { name: 'Shift counts' }) });
	await expect(section.getByText('25,000')).toHaveCount(0); // the expected figure stays hidden
	await section.getByLabel('Shift starting at').fill('06:00');
	await section.getByLabel('Cash in the tin').fill('24000');
	await section.getByLabel('Shift note').fill('Short change');
	await section.getByRole('button', { name: 'Save count' }).click();
	await expect.poll(() => posted).toMatchObject({ shift: '06:00', counted: 24000, note: 'Short change' });
	await expect(section.getByRole('listitem').filter({ hasText: '06:00' })).toContainText('25,000');
});

const history = [
	{ day: '2026-11-25', shift: '14:00', opening: 24000, expected: 30000, counted: 30000, note: '', countedBy: 'Daniel Tran' },
	{ day: '2026-11-25', shift: '06:00', opening: 20000, expected: 25000, counted: 24000, note: 'Short change', countedBy: 'Lan Vo' }
];

for (const width of [390, 744]) {
	test(`F14: the shift history reads as a handover chain and fits at ${width}`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await loginAs(page, 'lan@hotel.com');
		await page.route(/\/api\/end-of-day\?/, (r) => r.fulfill({ json: { day: '2026-11-25', currency: 'VND', total: 0, expectedCash: 20000, float: 20000, paymentCount: 0, pendingRefunds: 0, byMethod: [], byPerson: [], close: null } }));
		await page.route(/\/api\/end-of-day\/shift-counts$/, (r) => r.fulfill({ json: history }));
		await page.goto('/money/end-of-day');
		const section = page.locator('section', { has: page.getByRole('heading', { name: 'Shift counts' }) });
		// the line between the two shifts says who passed the cash on and what it opened with
		await expect(section.getByText('Lan Vo handed over ₫24,000. The 14:00 shift opened with it.')).toBeVisible();
		const late = section.getByRole('listitem').filter({ hasText: '14:00 · Daniel Tran' });
		await expect(late).toContainText('The count matches.');
		const early = section.getByRole('listitem').filter({ hasText: '06:00 · Lan Vo' });
		await expect(early).toContainText('Short by ₫1,000.');
		for (const fact of ['Opening', 'Expected cash', 'Counted cash']) await expect(early.getByText(fact, { exact: true })).toBeVisible(); // each figure is named
		const box = await early.boundingBox();
		expect(box!.x + box!.width).toBeLessThanOrEqual(width);
		const sideways = await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth);
		expect(sideways).toBe(false);
	});
}
