import { expect, test, type Page } from '@playwright/test';

// The guest page of "Are you still coming?", one test per board state, on a 390 px phone.
test.use({ viewport: { width: 390, height: 844 } });
test.beforeEach(async ({ page }) => {
	expect((await page.request.get('/api/test/clear-limits')).status()).toBe(204);
});

const link = async (page: Page, cancelled = false) =>
	((await (await page.request.get('/api/test/reconfirm' + (cancelled ? '?cancelled=1' : ''))).json()) as { path: string }).path;
const noSideScroll = (page: Page) => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth);

test('ask: the stay, an arrival time and two answers, with 44 px controls', async ({ page }) => {
	await page.goto(await link(page));
	await expect(page.getByRole('heading', { name: 'Are you still coming?' })).toBeVisible();
	await expect(page.getByText(/Nights: \d/)).toBeVisible();
	await expect(page.getByLabel(/When do you think you will arrive/)).toBeVisible();
	await expect(page.getByRole('button', { name: 'I need to change or cancel' })).toBeVisible();
	for (const c of await page.getByRole('button').all()) expect((await c.boundingBox())!.height).toBeGreaterThanOrEqual(44);
	expect(await noSideScroll(page)).toBe(true);
});

test('done, then already: the first answer is kept and the page says so on a second visit', async ({ page }) => {
	const path = await link(page);
	await page.goto(path);
	await page.getByLabel(/When do you think you will arrive/).selectOption('18:00');
	await page.getByRole('button', { name: 'Yes, I am coming' }).click();
	await expect(page.getByRole('status')).toContainText('Your stay is confirmed');
	await page.goto(path);
	await expect(page.getByRole('status')).toContainText('You already confirmed');
});

test('invalid: a link that does not exist', async ({ page }) => {
	await page.goto('/reconfirm/00000000-0000-0000-0000-000000000000/' + '0'.repeat(64));
	await expect(page.getByRole('alert')).toContainText('not valid');
	// a guest who cannot answer is told whom to ask
	await expect(page.getByText('Contact the hotel that sent you this email')).toBeVisible();
});

test('cancelled booking: nothing to confirm', async ({ page }) => {
	await page.goto(await link(page, true));
	await expect(page.getByRole('status')).toContainText('This booking was cancelled');
	await expect(page.getByRole('button', { name: 'Yes, I am coming' })).toHaveCount(0);
});

test('offline: the answer is kept on the phone, and Try again sends it once', async ({ page, context }) => {
	await page.goto(await link(page));
	await expect(page.getByLabel(/When do you think you will arrive/)).toBeVisible();
	let sent = 0;
	await page.route('**/api/reconfirm/**', (route) => (route.request().method() === 'POST' ? (sent++, route.continue()) : route.continue()));
	await context.setOffline(true);
	await page.getByRole('button', { name: 'Yes, I am coming' }).click();
	await expect(page.getByRole('alert')).toContainText('No connection. Your details are kept on this phone.');
	await context.setOffline(false);
	await page.getByRole('button', { name: 'Try again' }).click();
	await expect(page.getByRole('status')).toContainText('Your stay is confirmed');
	expect(sent).toBe(1);
});

test('right to left: the page mirrors and nothing scrolls sideways', async ({ page }) => {
	await page.goto(await link(page));
	await page.evaluate(() => document.documentElement.setAttribute('dir', 'rtl'));
	expect(await noSideScroll(page)).toBe(true);
	const h = await page.getByRole('heading').boundingBox();
	expect(h!.x + h!.width).toBeGreaterThan(300); // the heading sits at the right edge
});

test('night arrival: after 23:00 the page tells the guest to call the hotel when they land', async ({ page }) => {
	await page.route('**/api/reconfirm/**', (r) =>
		r.request().method() === 'GET'
			? r.fulfill({ json: { state: 'ask', hotel: 'Sunrise Hotel', phone: '+84 28 3822 0000', roomType: 'Deluxe', checkIn: '2026-11-25', checkOut: '2026-11-27', nights: 2, guest: 'Ivan P.' } })
			: r.continue()
	);
	await page.goto(await link(page));
	await expect(page.getByText('+84 28 3822 0000')).toBeHidden();
	await page.getByLabel(/When do you think you will arrive/).selectOption('23:00');
	await expect(page.getByText('Night arrival. Call +84 28 3822 0000 when you land.')).toBeVisible();
	expect(await noSideScroll(page)).toBe(true);
});

test('on a wide screen the answer stays in one form-width column', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 800 });
	await page.goto(await link(page));
	const box = await page.getByRole('button', { name: 'Yes, I am coming' }).boundingBox();
	expect(box!.width).toBeLessThanOrEqual(416);
});
