import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Browser, type Page } from '@playwright/test';
import { personPage } from './auto-helpers';

// Staff of the kitchen, housekeeping and desk open every ops screen on a phone and at a desk.
// Each screen must load without a server error or a console error, must not scroll sideways, and must pass axe.
const screens = ['/meals', '/meals/buy', '/meals/dishes', '/meals/orders', '/rooms', '/issues', '/lost-and-found', '/shift', '/team', '/team/schedule', '/team/time-off'];
const people: [string, string][] = [
	['kitchen', 'kitchen@hotel.com'],
	['housekeeping', 'tuan@hotel.com'],
	['front desk', 'daniel@hotel.com'],
	['manager', 'mai@hotel.com']
];
const widths = (process.env.OPS_WIDTHS ?? '320,390,1280').split(',').map(Number);

/** Opens a screen and returns what is wrong with it, as short lines. */
async function problems(page: Page, path: string, who: string, width: number): Promise<string[]> {
	const found: string[] = [];
	const tag = `${who} ${width}px ${path}`;
	if (process.env.OPS_TRACE) console.log(`walking ${tag}`);
	let refused = false; // a screen the role may not use asks for its data and is told no; the browser logs that, the screen must still explain
	const onResponse = (r: { status(): number; url(): string }) => {
		if (r.status() === 403) refused = true;
		if (r.status() >= 500) found.push(`${tag}: ${r.status()} from ${r.url()}`);
	};
	const onConsole = (m: { type(): string; text(): string }) => m.type() === 'error' && !/status of 403/.test(m.text()) && found.push(`${tag}: console error ${m.text().slice(0, 120)}`);
	const onError = (e: Error) => found.push(`${tag}: page error ${e.message.slice(0, 120)}`);
	page.on('response', onResponse);
	page.on('console', onConsole);
	page.on('pageerror', onError);
	try {
		await page.setViewportSize({ width, height: 900 });
		await page.goto(path);
		await page.waitForLoadState('networkidle');
		await page.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => undefined))));
		if (await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth)) found.push(`${tag}: scrolls sideways`);
		const axe = (await new AxeBuilder({ page }).analyze()).violations.map((v) => `${v.id} ${v.nodes[0]?.html.slice(0, 80)}`);
		if (axe.length) found.push(`${tag}: axe ${axe.join(' | ')}`);
		const text = (await page.locator('main').innerText().catch(() => '')).trim();
		if (text === '') found.push(`${tag}: blank page`);
		else if (refused && !/access|permission|allowed|ask /i.test(text)) found.push(`${tag}: refused by the server but the screen does not say so: ${text.replace(/\s+/g, ' ').slice(0, 100)}`);
	} finally {
		page.off('response', onResponse);
		page.off('console', onConsole);
		page.off('pageerror', onError);
	}
	return found;
}

for (const [who, email] of people) {
	test(`${who} opens every kitchen, housekeeping and desk screen on a 320, 390 and 1280 wide screen`, async ({ browser, baseURL }) => {
		test.setTimeout(300_000);
		const { ctx, page } = await personPage(browser, baseURL, email);
		try {
			const all: string[] = [];
			for (const width of widths) for (const path of screens) all.push(...(await problems(page, path, who, width)));
			expect(all, all.join('\n')).toEqual([]);
		} finally {
			await ctx.close();
		}
	});
}

/** A hotel that was just created: no rooms, dishes, guests or packages. The owner is signed in on a 390 wide phone. */
async function newEmptyHotel(browser: Browser, baseURL: string | undefined) {
	const ctx = await browser.newContext({ baseURL, viewport: { width: 390, height: 900 } });
	const page = await ctx.newPage();
	const email = `owner-${Date.now()}@empty.example`;
	await page.goto('/sign-up');
	await page.getByLabel('Hotel name').fill('Empty Harbour');
	await page.getByLabel('Your email').fill(email);
	await page.getByRole('button', { name: 'Create hotel' }).click();
	await expect(page.getByRole('heading', { name: 'Check your email' })).toBeVisible();
	await page.goto((await (await page.request.get(`/api/test/last-link?email=${email}`)).text()).trim());
	await page.getByLabel('Your name').fill('Empty Owner');
	await page.getByLabel('Choose a password').fill('twelve chars ok');
	await page.getByRole('button', { name: 'Create account' }).click();
	await expect(page.getByRole('heading', { name: 'Enter the code we emailed you' })).toBeVisible();
	await page.getByLabel('Code').fill((await (await page.request.get(`/api/test/last-code?email=${email}`)).text()).trim());
	await page.getByRole('button', { name: 'Continue' }).click();
	await expect(page).toHaveURL(/\/welcome/);
	return { ctx, page };
}

test('owner of a hotel with nothing in it opens each ops screen: it settles after a few calls, is not blank, does not scroll sideways and passes axe', async ({ browser, baseURL }) => {
	test.setTimeout(300_000); // one sign-up only: the sign-up form allows a few a minute
	const { ctx, page } = await newEmptyHotel(browser, baseURL);
	try {
		const slow: string[] = [];
		let calls = 0;
		page.on('request', (r) => r.url().includes('/api/') && calls++);
		for (const path of screens) {
			calls = 0;
			await page.goto(path, { waitUntil: 'domcontentloaded', timeout: 30_000 });
			await page.waitForTimeout(3000);
			if (calls >= 40) slow.push(`${path} asked the server ${calls} times in 3 seconds`);
			if ((await page.locator('main').innerText()).trim() === '') slow.push(`${path} is blank`);
			if (await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth)) slow.push(`${path} scrolls sideways`);
			const axe = (await new AxeBuilder({ page }).analyze()).violations.map((v) => v.id);
			if (axe.length) slow.push(`${path} axe ${axe.join(' ')}`);
		}
		expect(slow, slow.join(', ')).toEqual([]);
	} finally {
		await ctx.close();
	}
});
