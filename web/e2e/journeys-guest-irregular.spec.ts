import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Browser, type Page } from '@playwright/test';
import { addDays, api, hotelToday, personPage, offers, pickStay, selectRoom } from './auto-helpers';
import { expectCleanScreen } from './journey-checks';

// Guest side, the irregular days: no rooms, bad codes, dead links, slow phones, a hotel with nothing set up.
// Each test names a situation a front desk or a guest really meets, and checks the guest is told what to do next.

// The site limits one address to a few requests a minute, and every test here comes from the same address.
test.beforeEach(async ({ request }) => {
	expect((await request.get('/api/test/clear-limits')).status()).toBe(204);
});

const day = (n: number) => addDays(new Date().toISOString().slice(0, 10), n);

const watch = (page: Page) => {
	const bad: string[] = [];
	page.on('pageerror', (e) => bad.push(String(e)));
	page.on('response', (r) => r.status() >= 500 && bad.push(`${r.status()} ${r.url()}`));
	return bad;
};

const noSideways = (page: Page) => page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth);

async function search(page: Page, from: string, to: string) {
	await pickStay(page, from, to);
}

// Every sign-in screen in the languages the hotel staff read, at the phone and desktop widths.
for (const [code, word] of [['vi', 'Tiếng Việt'], ['es', 'Español'], ['zh-Hans', '简体中文'], ['pt', 'Português']] as const) {
	for (const width of [320, 390, 1280]) {
		test(`staff sign-in in ${word} at ${width}px fits the screen, shows no message keys and passes axe`, async ({ page }) => {
			await page.addInitScript((c) => localStorage.setItem('staffLocale', c), code);
			await page.setViewportSize({ width, height: 800 });
			await page.goto('/sign-in');
			await page.waitForLoadState('networkidle');
			expect(await page.evaluate(() => document.documentElement.lang)).toBe(code);
			expect(await noSideways(page), 'sideways scroll').toBe(true);
			const text = await page.locator('body').innerText();
			expect(text, 'a raw message key shows').not.toMatch(/\b(signin|shell|auth|demo)\.[a-z_]+/);
			expect((await new AxeBuilder({ page }).analyze()).violations.map((v) => v.id)).toEqual([]);
		});
	}
}

test('guest looks for dates when every room is taken and is told to try other dates', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const desk = await personPage(browser, baseURL, 'owner@hotel.com');
	const from = day(20);
	const to = day(22);
	const stops: string[] = [];
	const types = (await api<{ id: string }[]>(desk.page, 'GET', '/api/room-types')).body;
	const plans = (await api<{ id: string; roomTypeId: string }[]>(desk.page, 'GET', '/api/rate-plans')).body;
	for (const ty of types) {
		const plan = plans.find((p) => p.roomTypeId === ty.id);
			if (!plan) continue; // a type another spec added with no price is never offered
		for (let i = 0; i < 200; i++) {
			const r = await api(desk.page, 'POST', '/api/reservations', { guest: { name: `Full House ${i}`, email: `full${i}@example.com`, phone: '+84 90 000 0000' }, rooms: [{ roomTypeId: ty.id, ratePlanId: plan.id, from, to, adults: 1, children: 0 }] });
			if (r.status !== 201) {
				stops.push(`${r.status} ${JSON.stringify(r.body)}`);
				break;
			}
		}
	}
	const ctx = await browser.newContext({ baseURL, viewport: { width: 390, height: 844 } });
	const page = await ctx.newPage();
	const bad = watch(page);
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');
	await search(page, from, to);
	await expect(page.getByText('Sold out for these dates').first(), stops.join(' | ')).toBeVisible();
	await expect(page.getByRole('button', { name: /Select room/ })).toHaveCount(0);
	await expectCleanScreen(page, 'sold-out dates');
	expect(bad).toEqual([]);
	await desk.ctx.close();
	await ctx.close();
});

test('guest on a 320 px phone books at the hotel from search to confirmation', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const ctx = await browser.newContext({ baseURL, viewport: { width: 320, height: 640 } });
	const page = await ctx.newPage();
	const bad = watch(page);
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');
	await expectCleanScreen(page, '320 rooms');
	await selectRoom(page);
	await page.getByLabel('Full name').fill('Nguyễn Thị Hồng Ngọc Phương Anh');
	await page.getByLabel('Email').fill(`narrow.${Date.now()}@example.com`);
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
	await page.getByLabel('I have read the hotel policies').check({ force: true });
	await expectCleanScreen(page, '320 details');
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	await expect(page.getByRole('heading', { name: 'Your booking is confirmed' })).toBeVisible();
	await expectCleanScreen(page, '320 confirmation');
	expect(bad).toEqual([]);
	await ctx.close();
});

test('guest types a promo code that does not exist and can remove it and still book', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const ctx = await browser.newContext({ baseURL, viewport: { width: 390, height: 844 } });
	const page = await ctx.newPage();
	const bad = watch(page);
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');
	await page.getByRole('button', { name: /Change/ }).click();
	await page.getByLabel('Promo code (optional)').fill('NOSUCHCODE');
	await page.getByRole('button', { name: 'Show rooms' }).click();
	await expect(page.getByRole('alert').filter({ hasText: 'That code is not valid.' })).toBeVisible();
	await expectCleanScreen(page, 'wrong promo');
	await page.getByRole('button', { name: 'Remove code' }).click();
	await expect(offers(page)).toBeVisible();
	expect(bad).toEqual([]);
	await ctx.close();
});

test('guest opens a manage link that is wrong and asks for a new one', async ({ browser, baseURL }) => {
	const ctx = await browser.newContext({ baseURL, viewport: { width: 320, height: 640 } });
	const page = await ctx.newPage();
	const bad = watch(page);
	await page.goto('/book/main-hotel/manage?token=not-a-real-link');
	await page.waitForLoadState('networkidle');
	await expect(page.getByText('This link is not valid any more. Ask for a new one.')).toBeVisible();
	await page.getByRole('link', { name: 'Get a new link' }).click();
	await expect(page.getByLabel('Booking code')).toBeVisible();
	await expectCleanScreen(page, 'expired manage link');
	expect(bad).toEqual([]);
	await ctx.close();
});

test('guest asks for a manage link with a booking code that does not exist and learns nothing', async ({ browser, baseURL }) => {
	const ctx = await browser.newContext({ baseURL, viewport: { width: 390, height: 844 } });
	const page = await ctx.newPage();
	const bad = watch(page);
	await page.goto('/book/main-hotel/manage');
	await page.getByLabel('Booking code').fill('NO-SUCH-CODE');
	await page.getByLabel('Email').fill('nobody@example.com');
	await page.getByRole('button', { name: 'Send me the link' }).click();
	await expect(page.getByText(/we have sent a link/i)).toBeVisible();
	await expectCleanScreen(page, 'manage link unknown code');
	expect(bad).toEqual([]);
	await ctx.close();
});

test('a page that opens on a slow network shows the rooms and never an error', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const ctx = await browser.newContext({ baseURL, viewport: { width: 390, height: 844 } });
	const page = await ctx.newPage();
	const bad = watch(page);
	await page.route('**/api/public/**', async (route) => {
		await new Promise((r) => setTimeout(r, 2500));
		await route.continue();
	});
	await page.goto('/book/main-hotel');
	await expect(offers(page)).toBeVisible({ timeout: 30_000 });
	await search(page, day(30), day(32));
	await expect(offers(page)).toBeVisible({ timeout: 30_000 });
	await expectCleanScreen(page, 'slow network');
	expect(bad).toEqual([]);
	await ctx.close();
});

test('guest loses the connection while searching, is told so and can search again', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const ctx = await browser.newContext({ baseURL, viewport: { width: 390, height: 844 } });
	const page = await ctx.newPage();
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');
	await ctx.setOffline(true);
	await search(page, day(40), day(42));
	await page.waitForTimeout(1500);
	const offlineText = await page.locator('body').innerText();
	expect(offlineText, 'the page says nothing when the connection is lost').toMatch(/connection|offline|try again|went wrong/i);
	await ctx.setOffline(false);
	await search(page, day(40), day(42));
	await expect(offers(page)).toBeVisible();
	await ctx.close();
});

test('kiosk tablet is paired and a guest types a booking code that is wrong', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const desk = await personPage(browser, baseURL, 'owner@hotel.com');
	expect((await api(desk.page, 'PUT', '/api/kiosk/settings', { enabled: true })).status).toBeLessThan(300);
	const code = (await api<{ code: string }>(desk.page, 'POST', '/api/kiosk/pairing-codes', { name: 'Lobby tablet' })).body.code;
	const ctx = await browser.newContext({ baseURL, viewport: { width: 1024, height: 768 } });
	const page = await ctx.newPage();
	const bad = watch(page);
	await page.goto('/book/main-hotel/kiosk');
	await page.getByLabel(/Pairing code/).fill('000000');
	await page.getByRole('button', { name: /Pair this tablet/ }).click();
	await expect(page.getByText('That code did not work. Check it and try again.')).toBeVisible();
	await page.getByLabel(/Pairing code/).fill(code);
	await page.getByRole('button', { name: /Pair this tablet/ }).click();
	await page.getByRole('button', { name: /Check in/ }).click();
	await page.getByLabel(/Booking code/).fill('NOPE-0000');
	await page.getByLabel(/Last name/).fill('Nobody');
	await page.getByRole('button', { name: /Find my booking/ }).click();
	await expect(page.getByText(/could not find that booking/i)).toBeVisible();
	await expectCleanScreen(page, 'kiosk wrong code');
	expect(bad).toEqual([]);
	await desk.ctx.close();
	await ctx.close();
});

void hotelToday;

// A hotel that has only just signed up: no rooms, photos, policy text, map or phone.
async function newEmptyHotel(browser: Browser, baseURL: string | undefined) {
	const ctx = await browser.newContext({ baseURL, viewport: { width: 1280, height: 900 } });
	const page = await ctx.newPage();
	const email = `empty${Date.now().toString(36)}@harbour.example`;
	await page.goto('/sign-up');
	await page.getByLabel('Hotel name').fill(`Empty Harbour ${Date.now().toString(36)}`);
	await page.getByLabel('Your email').fill(email);
	await page.getByRole('button', { name: 'Create hotel' }).click();
	await expect(page.getByRole('heading', { name: 'Check your email' })).toBeVisible();
	await page.goto((await (await page.request.get(`/api/test/last-link?email=${email}`)).text()).trim());
	await page.getByLabel('Your name').fill('Harbour Owner');
	await page.getByLabel('Choose a password').fill('twelve chars ok');
	await page.getByRole('button', { name: 'Create account' }).click();
	await expect(page.getByRole('heading', { name: 'Enter the code we emailed you' })).toBeVisible();
	await page.getByLabel('Code').fill((await (await page.request.get(`/api/test/last-code?email=${email}`)).text()).trim());
	await page.getByRole('button', { name: 'Continue' }).click();
	await expect(page).toHaveURL(/\/welcome/);
	const site = await api<{ slug: string }>(page, 'GET', '/api/site');
	expect(site.status).toBe(200);
	return { ctx, page, slug: site.body.slug };
}

test('guests open the booking, manage and kiosk pages of a hotel that has no rooms yet, in every theme, and never meet an error', async ({ browser, baseURL }) => {
	test.setTimeout(300_000);
	const owner = await newEmptyHotel(browser, baseURL);
	const guest = await browser.newContext({ baseURL, viewport: { width: 320, height: 640 } });
	const page = await guest.newPage();
	const bad = watch(page);
	for (const theme of ['classic', 'elegant', 'modern', 'retreat', 'simple', 'busy', 'tech']) {
		expect((await api(owner.page, 'PUT', '/api/site/theme', { theme })).status, theme).toBeLessThan(300);
		await page.request.get('/api/test/clear-limits');
		// the manage and kiosk pages share every theme's header, so two themes are enough for them
		for (const path of theme === 'elegant' || theme === 'busy' ? ['', '/manage', '/kiosk'] : ['']) {
			const res = await page.goto(`/book/${owner.slug}${path}`);
			await page.waitForLoadState('networkidle');
			const at = `${theme} ${path || 'booking page'}`;
			expect(res?.status(), at).toBeLessThan(500);
			if (!(await noSideways(page))) {
				await page.screenshot({ path: `test-results/w5-sideways-${theme}${path.replace('/', '-')}.png` });
				const wide = await page.evaluate(() => [...document.querySelectorAll('body *')].filter((e) => e.getBoundingClientRect().right > document.documentElement.clientWidth + 1).slice(0, 5).map((e) => `${e.tagName}.${e.className} ${Math.round(e.getBoundingClientRect().right)}`));
				expect.soft(wide, `${at} scrolls sideways`).toEqual([]);
			}
			let text = (await page.locator('body').innerText()).trim();
			if (text.includes('Internal Error')) {
				// the dev server sometimes cannot hand over a theme file the first time it compiles it, and a build does not
				await page.reload();
				await page.waitForLoadState('networkidle');
				text = (await page.locator('body').innerText()).trim();
			}
			expect.soft(text.length, `${at} is nearly blank: ${JSON.stringify(text)}`).toBeGreaterThan(20);
			if (!path) expect.soft(text, `${at} gives no next step`).toMatch(/no rooms|not available|contact|ask|call|email|phone/i);
		}
	}
	expect(bad).toEqual([]);
	await guest.close();
	await owner.ctx.close();
});

test('guest cancels a stay that starts tomorrow, is told the hotel keeps a fee before confirming, and cannot cancel twice', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const ctx = await browser.newContext({ baseURL, viewport: { width: 320, height: 640 } });
	const page = await ctx.newPage();
	const bad = watch(page);
	const email = `late${Date.now().toString(36)}@example.com`;
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');
	await search(page, day(1), day(2));
	// the Flexible rate charges the first night for a late cancel; other specs add plans that do not
	await offers(page).waitFor();
	const fold = page.locator('[data-part="rates-fold"] > summary').first();
	if (await fold.count()) await fold.click();
	await page.locator('[data-part="rate"]').filter({ has: page.getByRole('heading', { name: 'Flexible', exact: true }) }).first().getByRole('button', { name: 'Select room' }).click();
	await page.getByLabel('Full name').fill('Late Canceller');
	await page.getByLabel('Email').fill(email);
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
	await page.getByLabel('I have read the hotel policies').check({ force: true });
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	const code = (await page.getByText('Booking code').locator('strong').textContent()) ?? '';
	await page.goto('/book/main-hotel/manage');
	await page.getByLabel('Booking code').fill(code);
	await page.getByLabel('Email').fill(email);
	await page.getByRole('button', { name: 'Send me the link' }).click();
	await expect(page.getByText(/we have sent a link/i)).toBeVisible();
	await page.goto((await (await page.request.get(`/api/test/last-link?email=${email}`)).text()).trim());
	await page.getByRole('button', { name: 'Cancel booking' }).click();
	await expect(page.getByRole('dialog')).toContainText(/fee/i);
	await expectCleanScreen(page, 'late cancel dialog');
	await page.getByRole('dialog').getByRole('button', { name: 'Yes, cancel my booking' }).click();
	await expect(page.getByText('Your booking is cancelled.')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Cancel booking' })).toHaveCount(0);
	expect(bad).toEqual([]);
	await ctx.close();
});

test('two guests choose the last suite and the second is told it is gone and can pick other dates', async ({ browser, baseURL }) => {
	test.setTimeout(150_000);
	const desk = await personPage(browser, baseURL, 'owner@hotel.com');
	const from = day(35);
	const to = day(36);
	const types = (await api<{ id: string; name: string }[]>(desk.page, 'GET', '/api/room-types')).body;
	const suite = types.find((ty) => ty.name === 'Suite')!;
	const plans = (await api<{ id: string; roomTypeId: string }[]>(desk.page, 'GET', '/api/rate-plans')).body;
	const plan = plans.find((p) => p.roomTypeId === suite.id)!;
	const book = (n: number) => api(desk.page, 'POST', '/api/reservations', { guest: { name: `Suite Holder ${n}`, email: `suite${n}@example.com`, phone: '+84 90 000 0000' }, rooms: [{ roomTypeId: suite.id, ratePlanId: plan.id, from, to, adults: 1, children: 0 }] });
	expect((await book(0)).status).toBe(201); // the hotel has 2 suites, so 1 is left
	const guests = [];
	for (const n of [1, 2]) {
		const ctx = await browser.newContext({ baseURL, viewport: { width: 390, height: 1500 } /* tall, so the sticky Confirm bar does not sit on the pay options */ });
		const page = await ctx.newPage();
		await page.request.get('/api/test/clear-limits');
		await page.goto('/book/main-hotel');
		await page.waitForLoadState('networkidle');
		await search(page, from, to);
		const card = page.locator('[data-part="room"]').filter({ has: page.getByRole('heading', { name: 'Suite' }) });
		const fold = card.locator('[data-part="rates-fold"]:not([open]) > summary');
		await fold.or(card.getByRole('button', { name: 'Select room' })).first().waitFor();
		if (await fold.count()) await fold.click();
		await card.getByRole('button', { name: 'Select room' }).click();
		await page.waitForLoadState('networkidle');
		await page.getByLabel('Full name').fill(`Last Room Guest ${n}`);
		await page.getByLabel('Email').fill(`lastroom${n}.${Date.now().toString(36)}@example.com`);
		await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
		await page.getByLabel('I have read the hotel policies').check({ force: true });
		guests.push({ ctx, page, bad: watch(page) });
	}
	await guests[0].page.getByRole('button', { name: 'Confirm booking' }).click();
	await expect(guests[0].page.getByRole('heading', { name: 'Your booking is confirmed' })).toBeVisible();
	await guests[1].page.getByRole('button', { name: 'Confirm booking' }).click();
	await expect(guests[1].page.getByText('The last room was just taken. Choose other dates or another room.')).toBeVisible();
	await expect(guests[1].page.getByRole('heading', { name: 'Your booking is confirmed' })).toHaveCount(0);
	await expectCleanScreen(guests[1].page, 'last room gone');
	await expect(guests[1].page.getByText('Sold out for these dates')).toBeVisible(); // the rooms are shown again with the suite marked gone
	await expect(guests[1].page.getByRole('button', { name: 'See the next free dates' })).toBeVisible(); // and a way on, not a dead end
	expect(guests[1].bad.filter((b) => !b.startsWith('409'))).toEqual([]);
	for (const g of guests) await g.ctx.close();
	await desk.ctx.close();
});
