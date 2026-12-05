import { expect, test } from '@playwright/test';

test('an address that is not a screen is a 404 with plain words, for staff and for guests', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	const staff = await page.goto('/nope-page');
	expect(staff?.status()).toBe(404);
	await expect(page.getByRole('heading', { name: 'We could not find this page' })).toBeVisible();
	await expect(page.getByText(/^You cannot open /)).toHaveCount(0);
	await expect(page).toHaveTitle(/We could not find this page · /);

	const guest = await page.goto('/book/nope');
	expect(guest?.status()).toBe(404);
	await expect(page.getByRole('heading', { name: 'We could not find this hotel' })).toBeVisible();
	await expect(page).toHaveTitle(/\S/);
});

test('the Team screen title uses the same separator as every other screen', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.goto('/team');
	await expect(page).toHaveTitle(/ · Hotel PMS$/);
});

test('a guest on a Vietnamese phone gets the missing-hotel page in Vietnamese with a way home', async ({ browser }) => {
	const context = await browser.newContext({ locale: 'vi-VN', viewport: { width: 320, height: 640 } });
	const page = await context.newPage();
	const res = await page.goto('/book/nope');
	expect(res?.status()).toBe(404);
	await expect(page.locator('html')).toHaveAttribute('lang', 'vi');
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Không tìm thấy khách sạn này');
	await expect(page.getByRole('link')).toHaveCount(1);
	const box = await page.getByRole('heading', { level: 1 }).boundingBox();
	expect(box!.x).toBeGreaterThanOrEqual(16);
	expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
	await context.close();
});

test('when the booking page is down the guest gets one sentence and a Try again button', async ({ page }) => {
	await page.goto('/book/main-hotel');
	await page.route('**/book/outage-hotel/__data.json*', (route) =>
		route.fulfill({ json: { type: 'data', nodes: [{ type: 'skip' }, { type: 'data', data: [{ lang: 1 }, 'en'] }, { type: 'error', status: 502, error: { message: 'The booking page is not available right now.' } }] } })
	);
	await page.evaluate(() => {
		const a = Object.assign(document.createElement('a'), { href: '/book/outage-hotel', id: 'to-outage' });
		document.body.append(a);
		a.click();
	});
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('The booking page is not answering');
	await expect(page.getByText(/charged|paid/i)).toHaveCount(0);
	await expect(page.getByRole('button', { name: 'Try again' })).toBeVisible();
});

test('a mistyped address under a hotel is a 404 in the guest page, not the staff shell', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	const res = await page.goto('/book/main-hotel/nope');
	expect(res?.status()).toBe(404);
	await expect(page.getByRole('heading', { name: 'We could not find this hotel' })).toBeVisible();
	await expect(page.getByRole('link', { name: 'Today' })).toHaveCount(0);
});
