import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

async function open(page: Page, posted: unknown[] = []) {
	await loginAs(page, 'mai@hotel.com');
	await page.route(/\/api\/cash-float$/, async (r) => {
		if (r.request().method() === 'PUT') {
			posted.push(r.request().postDataJSON());
			return r.fulfill({ status: 204 });
		}
		return r.fulfill({ json: { amount: 20_000_000, currency: 'VND' } });
	});
	await page.goto('/setup/cash-float');
}

test('F38: the cash in the tin is set in Setup and saved', async ({ page }) => {
	const posted: unknown[] = [];
	await open(page, posted);
	const box = page.getByLabel('Starting cash (VND)');
	await expect(box).toHaveValue('20000000');
	await box.fill('25000000');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('The float is saved.')).toBeVisible();
	expect(posted).toEqual([{ amount: 25_000_000 }]);
});

test('F38: a word in the box blocks saving and says what to type', async ({ page }) => {
	await open(page);
	await page.getByLabel('Starting cash (VND)').fill('lots');
	await expect(page.getByRole('button', { name: 'Save' })).toBeDisabled();
	await expect(page.getByText('Enter an amount of 0 or more.')).toBeVisible();
});

test('F38: the float has its own tab beside the other Setup pages', async ({ page }) => {
	await open(page);
	await expect(page.getByRole('button', { name: 'Cash float' })).toHaveAttribute('aria-pressed', 'true');
});

test('F38: a failed load says so and offers Try again', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.route(/\/api\/cash-float$/, (r) => r.fulfill({ status: 500, json: { error: { code: 'x', message: 'Nope' } } }));
	await page.goto('/setup/cash-float');
	await expect(page.getByRole('button', { name: 'Try again' })).toBeVisible();
});

for (const width of [390, 744, 1280]) {
	test(`F38: the float page fits at ${width}`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await open(page);
		await expect(page.getByLabel('Starting cash (VND)')).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth)).toBe(false);
	});
}
