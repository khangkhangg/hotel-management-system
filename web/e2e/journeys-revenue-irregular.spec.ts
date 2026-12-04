import { expect, test, type Browser, type Page } from '@playwright/test';
import { expectCleanScreen } from './journey-checks';
import { api, personPage } from './auto-helpers';

// Irregular days for owner, manager and revenue: a hotel with nothing in it yet, and a hotel with hundreds of guests.
// NOT RUN YET (fixme): the machine ran out of memory each time the browser run started, so these walks were never seen to pass. Flip to test() and run first.
// Every screen answers with no server error, has a heading and some words, and does not scroll sideways.

const screens = [
	'/today', '/bookings', '/calendar', '/guests', '/group', '/inbox',
	'/prices', '/prices/rates', '/prices/plans', '/prices/promo-codes', '/prices/suggestions', '/prices/yield', '/prices/sales', '/prices/sources',
	'/money', '/money/payments', '/money/reports', '/money/end-of-day', '/money/profit', '/money/payouts', '/money/invoices', '/money/statements',
	'/reviews', '/risk', '/team', '/setup', '/setup/channels', '/setup/booking-site', '/setup/sync-log', '/setup/long-stay', '/setup/rules', '/setup/checkout-rules', '/setup/branding', '/setup/activity',
];

/** Opens each screen, and says which ones answered with a server error, an empty page, or an unfinished value. */
async function walk(page: Page, label: string) {
	const broken: string[] = [];
	page.on('response', (r) => { if (r.status() >= 500) broken.push(`${r.status()} ${r.url()}`); });
	page.on('pageerror', (e) => broken.push(`script error ${e.message}`));
	for (const path of screens) {
		await page.goto(path);
		await page.waitForLoadState('networkidle');
		const url = new URL(page.url()).pathname;
		if (url === '/sign-in') { broken.push(`${path} sent a signed-in person to sign in`); continue; }
		const text = await page.locator('main').first().innerText().catch(() => '');
		if (text.trim().length < 20) broken.push(`${path} is blank`);
		if (/\b(undefined|NaN|null|\[object)\b/.test(text)) broken.push(`${path} shows an unfinished value: ${text.match(/.{0,20}\b(undefined|NaN|null|\[object)\b.{0,20}/)?.[0]}`);
		const sideways = await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth);
		if (sideways) broken.push(`${path} scrolls sideways`);
	}
	expect(broken, label).toEqual([]);
}

async function secondHotelManager(browser: Browser, baseURL: string | undefined, width: number) {
	const ctx = await browser.newContext({ baseURL, viewport: { width, height: 900 } });
	const page = await ctx.newPage();
	await page.goto('/sign-in');
	await page.getByLabel('Email').fill('multi@hotel.com');
	await page.getByLabel('Password').fill('twelve chars ok');
	await page.getByRole('button', { name: 'Sign in' }).click();
	await page.getByLabel('Code').fill((await (await page.request.get('/api/test/last-code?email=multi@hotel.com')).text()).trim());
	await page.getByRole('button', { name: 'Continue' }).click();
	await page.getByRole('button', { name: /^Second Hotel/ }).click();
	await expect(page).toHaveURL('/today');
	return { ctx, page };
}

for (const width of [390, 1280]) {
	test.fixme(`a manager of a hotel with no rooms, guests, channels or reviews opens every screen at ${width}px`, async ({ browser, baseURL }) => {
		test.setTimeout(300_000);
		const { ctx, page } = await secondHotelManager(browser, baseURL, width);
		try {
			await walk(page, 'empty hotel');
			await page.goto('/today');
			await expectCleanScreen(page, 'empty hotel Today');
		} finally {
			await ctx.close();
		}
	});
}

test.fixme('the owner of the sample hotel opens every revenue screen on a phone', async ({ browser, baseURL }) => {
	test.setTimeout(300_000);
	const { ctx, page } = await personPage(browser, baseURL, 'owner@hotel.com', { width: 390, height: 900 });
	try {
		await walk(page, 'sample hotel as owner on a phone');
		expect((await api<unknown[]>(page, 'GET', '/api/guests')).status).toBe(200);
	} finally {
		await ctx.close();
	}
});
