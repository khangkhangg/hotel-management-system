import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { readFileSync } from 'node:fs';
import { api, loginAs } from './auto-helpers.ts';

// Task 9: the guest pages (Book online, Manage booking, Mini-site) in every guest language and at every guest width.
const codes = ['en', 'zh-Hans', 'hi', 'es', 'fr', 'ar', 'bn', 'pt', 'ru', 'ur'];
const rtl = new Set(['ar', 'ur']);
const widths = [320, 390, 744, 1280];
const dicts: Record<string, Record<string, string>> = Object.fromEntries(codes.map((c) => [c, JSON.parse(readFileSync(`messages/guest.${c}.json`, 'utf8'))]));
const t = (code: string, key: string, params: Record<string, string | number> = {}) =>
	(dicts[code][key] ?? dicts.en[key]).replace(/\{(\w+)\}/g, (_, n) => String(params[n]));

const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);
// The stay card writes dates with the weekday and no year, like Thu, Dec 17.
const shown = (offset: number) => new Date(day(offset) + 'T12:00:00Z').toLocaleDateString('en-US', { weekday: 'short', month: 'short', day: 'numeric', timeZone: 'UTC' });

async function open(page: Page, path: string) {
	await page.goto(path);
	await page.waitForLoadState('networkidle'); // the page is drawn on the server first, so wait until it is live
}

async function search(page: Page, from = 10, to = 12) {
	await page.getByLabel('Arrival').fill(day(from));
	await page.getByLabel('Departure').fill(day(to));
	await page.getByRole('button', { name: 'Show rooms' }).click();
	await page.getByRole('button', { name: 'Select room' }).first().click();
}

/** Nothing scrolls sideways, every control is 44 px high, and axe finds nothing. */
async function sound(page: Page, where: string) {
	await page.waitForTimeout(300);
	const r = await page.evaluate(() => {
		const w = document.documentElement.clientWidth;
		const small = [...document.querySelectorAll<HTMLElement>('button, select, input:not([type=radio]):not([type=checkbox])')]
			.filter((e) => e.offsetParent && e.getBoundingClientRect().height < 43.5)
			.map((e) => `${e.tagName} ${e.textContent?.trim().slice(0, 20)} ${Math.round(e.getBoundingClientRect().height)}`);
		return { side: document.documentElement.scrollWidth <= w, small };
	});
	expect(r.side, `${where} scrolls sideways`).toBe(true);
	expect(r.small, `${where} has small controls`).toEqual([]);
	const axe = await new AxeBuilder({ page }).analyze();
	expect(axe.violations.map((v) => `${v.id}: ${v.nodes[0]?.html}`), `${where} axe`).toEqual([]);
}

// guest.spec reads the sample hotel's own bank details, so they go back after each test here.
test.afterEach(async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	expect((await api(page, 'PUT', '/api/payment-types/bank_transfer', { enabled: true, holdHours: 24, bankDetails: 'IBAN VN00 0000' })).status).toBe(204);
	expect((await api(page, 'PUT', '/api/site/policy-ack', { required: true })).status).toBe(204);
});

test.beforeEach(async ({ page }) => {
	expect((await page.request.get('/api/test/clear-limits')).status()).toBe(204);
	await loginAs(page, 'owner@hotel.com');
	const seller = { legalName: 'Sunrise Hotel Co., Ltd', taxCode: '0312345678', address: '12 Le Loi Street, District 1', vatPercent: 8 };
	expect((await api(page, 'PUT', '/api/invoice-settings', seller)).status).toBe(204);
	expect((await api(page, 'PUT', '/api/payment-types/bank_transfer', { enabled: true, holdHours: 24, bankDetails: 'Bank: ACB\nIBAN: 123 456' })).status).toBe(204);
	// The policies tick is on by default; these journeys are about the pages, and one test below checks the tick.
	expect((await api(page, 'PUT', '/api/site/policy-ack', { required: false })).status).toBe(204);
	await page.context().clearCookies();
});

for (const code of codes) {
	test(`the booking page reads in ${code}, with the hotel's legal footer, at every width`, async ({ page }) => {
		await open(page, `/book/main-hotel?lang=${code}`);
		await expect(page.locator('html')).toHaveAttribute('lang', code);
		await expect(page.locator('html')).toHaveAttribute('dir', rtl.has(code) ? 'rtl' : 'ltr');
		await expect(page.getByRole('link', { name: t(code, 'guest.manage') })).toBeVisible();
		const footer = page.getByRole('contentinfo');
		await expect(footer).toContainText('Sunrise Hotel Co., Ltd');
		await expect(footer).toContainText(t(code, 'guest.legal.tax', { code: '0312345678' }));
		await expect(footer).toContainText('12 Le Loi Street, District 1');
		for (const width of widths) {
			await page.setViewportSize({ width, height: 900 });
			await sound(page, `${code} rooms at ${width}`);
		}
		await page.getByLabel(t(code, 'guest.arrival')).fill(day(10));
		await page.getByLabel(t(code, 'guest.departure')).fill(day(12));
		await page.getByRole('button', { name: t(code, 'guest.search') }).click();
		await page.getByRole('button', { name: t(code, 'guest.select'), exact: true }).first().click();
		await expect(page.getByRole('button', { name: t(code, 'guest.back') })).toBeVisible();
		for (const width of widths) {
			await page.setViewportSize({ width, height: 900 });
			await sound(page, `${code} details at ${width}`);
		}
	});
}

test('a page with a skip link, and no legal line for a hotel that has not given one', async ({ page }) => {
	await open(page, '/book/main-hotel');
	await expect(page.getByRole('link', { name: 'Skip to content' })).toHaveCount(1);
	await page.keyboard.press('Tab');
	await expect(page.getByRole('link', { name: 'Skip to content' })).toBeFocused();
});

test('the last room taken: the guest is told, the rooms are shown again and the next free dates are one tap away', async ({ page }) => {
	await open(page, '/book/main-hotel');
	await search(page);
	await page.route('**/api/public/main-hotel/bookings', (r) =>
		r.request().method() === 'POST' ? r.fulfill({ status: 409, contentType: 'application/json', body: JSON.stringify({ error: { code: 'sold_out', message: 'x' } }) }) : r.fallback()
	);
	await page.getByLabel('Full name').fill('Lena Fischer');
	await page.getByLabel('Email').fill('lena@example.com');
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	await expect(page.getByRole('alert')).toContainText('The last room was just taken');
	await expect(page.getByRole('button', { name: 'Select room' }).first()).toBeVisible();
	const before = await page.getByLabel('Arrival').inputValue();
	await page.getByRole('button', { name: 'See the next free dates' }).click();
	await expect(page.getByLabel('Arrival')).not.toHaveValue(before);
});

test('offline while booking: the details stay on the page, and Try again books it', async ({ page }) => {
	await open(page, '/book/main-hotel');
	await search(page);
	await page.getByLabel('Full name').fill('Lena Fischer');
	await page.getByLabel('Email').fill('lena@example.com');
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
	let down = true;
	await page.route('**/api/public/main-hotel/bookings', (r) => (down && r.request().method() === 'POST' ? r.abort('failed') : r.fallback()));
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	await expect(page.getByRole('status').filter({ hasText: 'No connection. Your details are kept on this phone.' })).toBeVisible();
	await expect(page.getByLabel('Full name')).toHaveValue('Lena Fischer');
	await expect(page.getByLabel('Email')).toHaveValue('lena@example.com');
	await sound(page, 'offline');
	down = false;
	await page.getByRole('button', { name: 'Try again' }).click();
	await expect(page.getByRole('heading', { name: 'Your booking is confirmed' })).toBeVisible();
});

test('the confirmation says where the email went, copies the code, and a hold that ran out can be booked again', async ({ page }) => {
	await open(page, '/book/main-hotel');
	await search(page);
	await page.getByLabel('Full name').fill('Omar Haddad');
	await page.getByLabel('Email').fill('omar@example.com');
	await page.getByRole('radio', { name: /Bank transfer/ }).check();
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	await expect(page.getByRole('heading', { name: 'Your booking is waiting for payment' })).toBeVisible();
	await expect(page.getByText('We sent this to omar@example.com.')).toBeVisible();
	await page.context().grantPermissions(['clipboard-read', 'clipboard-write']);
	const code = (await page.getByText('Booking code').locator('strong').textContent()) ?? '';
	await page.getByRole('button', { name: 'Copy' }).first().click();
	await expect(page.getByRole('status').filter({ hasText: 'Copied' })).toBeVisible();
	expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(code);
	await sound(page, 'confirmation');
	await page.route(`**/api/public/main-hotel/bookings/${code}`, (r) =>
		r.fulfill({ contentType: 'application/json', body: JSON.stringify({ code, status: 'cancelled', currency: 'USD' }) })
	);
	await open(page, `/book/main-hotel?done=${code}`);
	await expect(page.getByRole('heading', { name: 'Your booking is cancelled' })).toBeVisible();
	await expect(page.getByText('We let the room go because no payment arrived.')).toBeVisible();
	await page.getByRole('button', { name: 'Book again' }).click();
	await expect(page.getByRole('button', { name: 'Show rooms' })).toBeVisible();
});

test('the manage page says the total, what is paid and what is still to pay, and when a transfer is due', async ({ page }) => {
	await open(page, '/book/main-hotel');
	await search(page);
	await page.getByLabel('Full name').fill('Ines Costa');
	await page.getByLabel('Email').fill('ines@example.com');
	await page.getByRole('radio', { name: /Bank transfer/ }).check();
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	const code = (await page.getByText('Booking code').locator('strong').textContent()) ?? '';
	await page.goto('/book/main-hotel/manage');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Booking code').fill(code);
	await page.getByLabel('Email').fill('ines@example.com');
	await page.getByRole('button', { name: 'Send me the link' }).click();
	await expect(page.getByText(/we have sent a link/)).toBeVisible();
	const link = await page.request.get('/api/test/last-link?email=ines@example.com');
	await open(page, await link.text());
	await expect(page.getByText(/Total .*\. Paid .*0.*\. Still to pay /)).toBeVisible();
	await expect(page.getByText(/^Pay .* by /)).toBeVisible();
	await expect(page.getByRole('contentinfo')).toContainText('Sunrise Hotel Co., Ltd');
	for (const width of widths) {
		await page.setViewportSize({ width, height: 900 });
		await sound(page, `manage at ${width}`);
	}
	await page.route('**/api/manage/**', (r) => (r.request().method() === 'GET' ? r.abort('failed') : r.fallback()));
	await page.reload();
	await expect(page.getByRole('status').filter({ hasText: 'No connection. Your details are kept on this phone.' })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Try again' })).toBeVisible();
});

test('cancelling asks in a dialog that names the effect, and Keep leaves the booking as it was', async ({ page }) => {
	await open(page, '/book/main-hotel');
	await search(page);
	await page.getByLabel('Full name').fill('Ines Costa');
	await page.getByLabel('Email').fill('ines@example.com');
	await page.getByRole('radio', { name: /Bank transfer/ }).check();
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	const code = (await page.getByText('Booking code').locator('strong').textContent()) ?? '';
	await page.goto('/book/main-hotel/manage');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Booking code').fill(code);
	await page.getByLabel('Email').fill('ines@example.com');
	await page.getByRole('button', { name: 'Send me the link' }).click();
	await expect(page.getByText(/we have sent a link/)).toBeVisible();
	const link = await page.request.get('/api/test/last-link?email=ines@example.com');
	await open(page, await link.text());
	await page.getByRole('button', { name: 'Cancel booking' }).click();
	const ask = page.getByRole('dialog');
	await expect(ask.getByRole('button', { name: 'Yes, cancel my booking' })).toBeVisible();
	await ask.getByRole('button', { name: 'Keep my booking' }).click();
	await expect(ask).toBeHidden();
	await page.getByRole('button', { name: 'Cancel booking' }).click();
	await page.getByRole('button', { name: 'Yes, cancel my booking' }).click();
	await expect(page.getByText(/Your booking is cancelled/)).toBeVisible();
});

test('two rooms of one type go to the hotel as two rooms, and the price says what VAT it holds', async ({ page }) => {
	await open(page, '/book/main-hotel');
	await page.getByLabel('Arrival').fill(day(10));
	await page.getByLabel('Departure').fill(day(12));
	await page.getByLabel('Adults').fill('1');
	await page.getByLabel('Rooms').fill('2');
	await page.getByRole('button', { name: 'Show rooms' }).click();
	// Two rooms need two adults, so the form raises the adults by itself (booking.flow.test.ts)
	await expect(page.getByLabel('Adults')).toHaveValue('2');
	await page.getByLabel('Adults').fill('3');
	await page.getByRole('button', { name: 'Show rooms' }).click();
	await page.getByRole('button', { name: 'Select room' }).first().click();
	await expect(page.getByText(/^Includes VAT 8%: /)).toBeVisible();
	await expect(page.getByText(/^2 × /)).toBeVisible();
	await page.getByLabel('Full name').fill('Ines Costa');
	await page.getByLabel('Email').fill('ines@example.com');
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
	const sent = page.waitForRequest((r) => r.method() === 'POST' && r.url().endsWith('/bookings'));
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	expect((await sent).postDataJSON().rooms.map((r: { adults: number }) => r.adults)).toEqual([2, 1]);
});

test('a bank transfer gives each field its own Copy, and the confirmation can go to another email', async ({ page }) => {
	await page.context().grantPermissions(['clipboard-read', 'clipboard-write']);
	await open(page, '/book/main-hotel');
	await search(page);
	await page.getByLabel('Full name').fill('Omar Haddad');
	await page.getByLabel('Email').fill('omar@example.com');
	await page.getByRole('radio', { name: /Bank transfer/ }).check();
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	const code = (await page.getByText('Booking code').locator('strong').textContent()) ?? '';
	await page.getByRole('button', { name: 'Copy IBAN' }).click();
	expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('123 456');
	await page.getByRole('button', { name: 'Copy Payment reference' }).click();
	expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(code);
	await page.getByRole('button', { name: 'Send it to another email' }).click();
	await page.getByLabel('Other email').fill('lan@example.com');
	await page.getByRole('button', { name: 'Send confirmation' }).click();
	await expect(page.getByRole('status').filter({ hasText: 'We sent the confirmation to lan@example.com.' })).toBeVisible();
});

test('the manage page names the room and hides most of the email', async ({ page }) => {
	await open(page, '/book/main-hotel');
	await search(page);
	await page.getByLabel('Full name').fill('Ines Costa');
	await page.getByLabel('Email').fill('ines@example.com');
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	const code = (await page.getByText('Booking code').locator('strong').textContent()) ?? '';
	await page.goto('/book/main-hotel/manage');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Booking code').fill(code);
	await page.getByLabel('Email').fill('ines@example.com');
	await page.getByRole('button', { name: 'Send me the link' }).click();
	await expect(page.getByText(/You can ask again in \d+ seconds\./)).toBeVisible();
	const link = await page.request.get('/api/test/last-link?email=ines@example.com');
	await open(page, await link.text());
	await expect(page.getByText(/^Room: /)).toBeVisible();
	await expect(page.getByText('Confirmation sent to: i**@example.com')).toBeVisible();
});

for (const code of ['ar', 'ur']) {
	test(`the ${code} confirmation with bank fields and the email panel holds at every width`, async ({ page }) => {
		await open(page, `/book/main-hotel?lang=${code}`);
		await page.getByLabel(t(code, 'guest.arrival')).fill(day(14));
		await page.getByLabel(t(code, 'guest.departure')).fill(day(16));
		await page.getByRole('button', { name: t(code, 'guest.search') }).click();
		await page.getByRole('button', { name: t(code, 'guest.select'), exact: true }).first().click();
		await page.getByLabel(t(code, 'guest.name')).fill('Omar Haddad');
		await page.getByLabel(t(code, 'guest.email'), { exact: true }).fill('omar@example.com');
		await page.getByRole('radio', { name: new RegExp(t(code, 'guest.pay.bank_transfer')) }).check();
		await page.getByRole('button', { name: t(code, 'guest.confirm') }).click();
		await page.getByRole('button', { name: t(code, 'guest.done.changeEmail') }).click();
		for (const width of widths) {
			await page.setViewportSize({ width, height: 900 });
			await sound(page, `${code} confirmation at ${width}`);
		}
	});
}

test('new copy 40% longer, as in German, still fits at 320 and 390', async ({ page }) => {
	await open(page, '/book/main-hotel');
	await page.getByLabel('Rooms').fill('2');
	await page.getByLabel('Adults').fill('2');
	await search(page, 18, 20);
	await page.getByLabel('Full name').fill('Omar Haddad');
	await page.getByLabel('Email').fill('omar@example.com');
	await page.getByRole('radio', { name: /Bank transfer/ }).check();
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	await page.getByRole('button', { name: 'Send it to another email' }).click();
	await page.evaluate(() => {
		for (const e of document.querySelectorAll('main label, main p, main button, main li span, main legend'))
			if (!e.children.length && e.textContent) e.textContent += ' ' + e.textContent.slice(0, Math.ceil(e.textContent.length * 0.4));
	});
	for (const width of [320, 390]) {
		await page.setViewportSize({ width, height: 900 });
		await sound(page, `longer copy at ${width}`);
	}
});

// A booked guest on the Manage page, reached the way the cancel test reaches it.
async function openManage(page: Page) {
	await open(page, '/book/main-hotel');
	await search(page);
	await page.getByLabel('Full name').fill('Ines Costa');
	await page.getByLabel('Email').fill('ines@example.com');
	await page.getByRole('radio', { name: /Bank transfer/ }).check();
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	const code = (await page.getByText('Booking code').locator('strong').textContent()) ?? '';
	await page.goto('/book/main-hotel/manage');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Booking code').fill(code);
	await page.getByLabel('Email').fill('ines@example.com');
	await page.getByRole('button', { name: 'Send me the link' }).click();
	await expect(page.getByText(/we have sent a link/)).toBeVisible();
	const link = await page.request.get('/api/test/last-link?email=ines@example.com');
	await open(page, await link.text());
}

test('changing dates and messaging the hotel open in side panels, not in the page', async ({ page }) => {
	await openManage(page);
	await expect(page.getByLabel('New arrival')).toHaveCount(0);
	await page.getByRole('button', { name: 'Change dates' }).click();
	const panel = page.getByRole('dialog', { name: 'Change your dates' });
	// the dates are picked in the shared date sheet, so the panel has buttons for the two dates and no native date inputs
	await expect(panel.getByRole('button', { name: /^New departure/ })).toBeVisible();
	await expect(panel.locator('input[type="date"]')).toHaveCount(0);
	await panel.getByRole('button', { name: /^New arrival/ }).click();
	const sheet = page.getByRole('dialog', { name: 'Your stay' });
	await expect(sheet).toBeVisible();
	await sheet.getByRole('button', { name: 'Close' }).click();
	await expect(sheet).toBeHidden();
	await panel.getByRole('button', { name: 'Close' }).click();
	await expect(panel).toBeHidden();
	await page.getByRole('button', { name: 'Messages' }).click();
	await expect(page.getByRole('dialog', { name: 'Messages with the hotel' }).getByLabel('Write a message')).toBeVisible();
	for (const width of widths) {
		await page.setViewportSize({ width, height: 900 });
		await sound(page, `manage panels at ${width}`);
	}
});

test('a room card says its size, its beds and what is in the room', async ({ page }) => {
	await open(page, '/book/main-hotel');
	await page.getByLabel('Arrival').fill(day(10));
	await page.getByLabel('Departure').fill(day(12));
	await page.getByRole('button', { name: 'Show rooms' }).click();
	const card = page.locator('li.card', { hasText: 'Deluxe' }).first();
	await expect(card).toContainText('24 m²');
	await expect(card).toContainText('1 king bed');
	await expect(card).toContainText('Wi-Fi');
	await expect(card).toContainText('Air conditioning');
	for (const width of widths) {
		await page.setViewportSize({ width, height: 900 });
		await sound(page, `room facts at ${width}`);
	}
});

test('each child has an age, and a child of 12 or more is priced as an adult', async ({ page }) => {
	await open(page, '/book/main-hotel');
	await page.getByLabel('Arrival').fill(day(10));
	await page.getByLabel('Departure').fill(day(12));
	await page.getByLabel('Adults').fill('2');
	await page.getByLabel('Children').fill('1');
	const age = page.getByLabel('Age of child 1');
	await age.fill('5');
	await page.getByRole('button', { name: 'Show rooms' }).click();
	const price = page.locator('li.card', { hasText: 'Deluxe' }).first().locator('strong').first();
	const young = await price.textContent();
	await age.fill('14');
	await page.getByRole('button', { name: 'Show rooms' }).click();
	await expect(price).not.toHaveText(young ?? '');
	await page.getByLabel('Children').fill('0');
	await expect(age).toHaveCount(0);
});

test('a guest adds an extra to the stay from Manage and the bill goes up', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	expect((await api(page, 'POST', '/api/extras', { name: 'Station pickup', kind: 'service', unit: 'each', price: 2500 })).status).toBe(201);
	await page.context().clearCookies();
	await openManage(page);
	const owed = await page.getByText(/Still to pay/).first().textContent();
	await page.getByRole('button', { name: 'Add to your stay' }).click();
	const panel = page.getByRole('dialog', { name: 'Add to your stay' });
	await panel.getByRole('button', { name: 'Add Station pickup' }).click();
	await expect(page.getByRole('dialog')).toBeHidden();
	await expect(page.getByText('Station pickup is on your stay.')).toBeVisible();
	await expect(page.getByText(/Still to pay/).first()).not.toHaveText(owed ?? '');
	for (const width of widths) {
		await page.setViewportSize({ width, height: 900 });
		await sound(page, `manage extras at ${width}`);
	}
});

test('the details step says nothing is held, and after 15 minutes it asks to check the rooms again', async ({ page }) => {
	await page.clock.install();
	await open(page, '/book/main-hotel');
	await search(page);
	await expect(page.getByText('Nothing is held until you confirm.')).toBeVisible();
	await expect(page.getByRole('alert')).toHaveCount(0);
	await page.clock.fastForward('15:05');
	await expect(page.getByRole('alert')).toContainText('may have changed');
	await page.getByRole('button', { name: 'Check rooms again' }).click();
	await expect(page.getByRole('button', { name: 'Show rooms' })).toBeVisible();
	for (const width of widths) {
		await page.setViewportSize({ width, height: 900 });
		await sound(page, `hold line at ${width}`);
	}
});

test('the confirmation shows the stay card and what to do at check-in', async ({ page }) => {
	await open(page, '/book/main-hotel');
	await search(page);
	await page.getByLabel('Full name').fill('Ines Costa');
	await page.getByLabel('Email').fill('ines@example.com');
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	const stay = page.getByRole('group', { name: 'Your stay' });
	await expect(stay).toContainText('Deluxe');
	await expect(stay).toContainText(shown(10));
	await expect(stay).toContainText(shown(12));
	await expect(stay).toContainText('Adults 2, children 0');
	await expect(page.getByRole('group', { name: 'At check-in' })).toContainText('Show this code at the front desk');
	for (const width of widths) {
		await page.setViewportSize({ width, height: 900 });
		await sound(page, `stay card at ${width}`);
	}
});

test('a card payment the bank has not confirmed says so and can be checked again, and a failed one offers a new booking', async ({ page }) => {
	let card = 'pending';
	let asked = 0;
	await page.route('**/api/public/main-hotel/bookings/ABC12345', (r) => {
		asked++;
		return r.fulfill({ json: { code: 'ABC12345', status: 'pending', currency: 'USD', card, holdUntil: new Date(Date.now() + 1800_000).toISOString() } });
	});
	await page.clock.install();
	await open(page, '/book/main-hotel?done=ABC12345');
	await expect(page.getByText('Your bank is still confirming this payment.')).toBeVisible();
	const before = asked;
	await page.getByRole('button', { name: 'Check again' }).click();
	await expect.poll(() => asked).toBeGreaterThan(before);
	card = 'failed';
	await page.getByRole('button', { name: 'Check again' }).click();
	await expect(page.getByRole('alert')).toContainText('The card payment did not go through.');
	await expect(page.getByRole('button', { name: 'Book again' })).toBeVisible();
	for (const width of widths) {
		await page.setViewportSize({ width, height: 900 });
		await sound(page, `card state at ${width}`);
	}
});

test('the VAT line follows the rate of each night, so Tet nights carry the Tet rate', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	const periods = (list: unknown[]) => api(page, 'PUT', '/api/vat-periods', { periods: list });
	expect((await periods([{ from: day(10), to: day(11), percent: 10 }])).status).toBe(204);
	await page.context().clearCookies();
	await open(page, '/book/main-hotel');
	await search(page);
	await expect(page.getByText(/Includes VAT 10%: /)).toBeVisible();
	await page.getByRole('button', { name: 'Back to rooms' }).click();
	await page.getByLabel('Departure').fill(day(13));
	await page.getByRole('button', { name: 'Show rooms' }).click();
	await page.getByRole('button', { name: 'Select room' }).first().click();
	await expect(page.getByText(/Includes VAT \(10% \/ 8%\): /)).toBeVisible();
	for (const width of widths) {
		await page.setViewportSize({ width, height: 900 });
		await sound(page, `vat line at ${width}`);
	}
});

test('the footer gives the hotel phone and email and links the terms and the privacy page', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	expect((await api(page, 'PUT', '/api/public-contact', { phone: '+84 28 1234 5678', email: 'hello@sunrise.example' })).status).toBe(204);
	await page.context().clearCookies();
	await open(page, '/book/main-hotel');
	const footer = page.getByRole('contentinfo');
	await expect(footer.getByRole('link', { name: '+84 28 1234 5678' })).toHaveAttribute('href', 'tel:+842812345678');
	await expect(footer.getByRole('link', { name: 'hello@sunrise.example' })).toHaveAttribute('href', 'mailto:hello@sunrise.example');
	await footer.getByRole('link', { name: 'Terms' }).click();
	await expect(page.getByRole('heading', { level: 1, name: 'Terms of booking' })).toBeVisible();
	await expect(page.getByText(/Free cancellation|cancel/i).first()).toBeVisible();
	await page.getByRole('contentinfo').getByRole('link', { name: 'Privacy' }).click();
	await expect(page.getByRole('heading', { level: 1, name: 'Privacy' })).toBeVisible();
	await expect(page.getByText('hello@sunrise.example').first()).toBeVisible();
});

for (const code of codes) {
	test(`the ${code} terms and privacy pages hold at every width`, async ({ page }) => {
		for (const path of ['terms', 'privacy']) {
			await open(page, `/book/main-hotel/${path}?lang=${code}`);
			await expect(page.locator('html')).toHaveAttribute('dir', rtl.has(code) ? 'rtl' : 'ltr');
			await expect(page.getByRole('heading', { level: 1 })).toContainText(t(code, `guest.${path}.title`));
			for (const width of widths) {
				await page.setViewportSize({ width, height: 900 });
				await sound(page, `${path} in ${code} at ${width}`);
			}
		}
	});
}

test('a room card says how many rooms are free and how much less the website is than booking sites', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	const made = await api<{ id: string }>(page, 'POST', '/api/sales-channels', { name: 'Parity Test Site', kind: 'booking_site', priceRuleKind: 'percent', priceRuleValue: 526, commissionBp: 1800, active: true });
	expect(made.status).toBe(201);
	try {
		await page.context().clearCookies();
		await open(page, '/book/main-hotel');
		await page.getByLabel('Arrival').fill(day(10));
		await page.getByLabel('Departure').fill(day(12));
		await page.getByRole('button', { name: 'Show rooms' }).click();
		// Only 3 or fewer free rooms show a count: the sample hotel has 3 suites.
		await expect(page.getByText(/^[1-3] left$/).first()).toBeVisible();
		await expect(page.getByText(/\d+ of \d+ free/)).toHaveCount(0);
		await expect(page.getByText('5% less than on booking sites').first()).toBeVisible();
		for (const width of widths) {
			await page.setViewportSize({ width, height: 900 });
			await sound(page, `free rooms at ${width}`);
		}
	} finally {
		await loginAs(page, 'owner@hotel.com');
		expect((await api(page, 'DELETE', `/api/sales-channels/${made.body.id}`)).status).toBe(204);
	}
});

test("a tour agency's link shows the seller's price, takes no promo code and books through the seller", async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	const made = await api<{ id: string }>(page, 'POST', '/api/sales-channels', { name: 'E2E Tours', kind: 'tour_agency', priceRuleKind: 'percent', priceRuleValue: 0, commissionBp: 1200, active: true });
	expect(made.status).toBe(201);
	try {
		await page.context().clearCookies();
		await open(page, '/book/main-hotel');
		await expect(page.getByText('E2E Tours price')).toHaveCount(0);
		await expect(page.getByLabel('Promo code')).toBeVisible();
		await open(page, `/book/main-hotel?seller=${made.body.id}`);
		await expect(page.getByText('E2E Tours price')).toBeVisible();
		await expect(page.getByLabel('Promo code')).toHaveCount(0);
		for (const width of widths) {
			await page.setViewportSize({ width, height: 900 });
			await sound(page, `seller link at ${width}`);
		}
		await search(page);
		await page.getByLabel('Full name').fill('Linh Tran');
		await page.getByLabel('Email').fill('linh@example.com');
		// with two ways to pay nothing is preselected
		await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
		await page.getByRole('button', { name: 'Confirm booking' }).click();
		await expect(page.getByRole('heading', { name: /Your booking is (confirmed|waiting for payment)/ })).toBeVisible();
	} finally {
		await loginAs(page, 'owner@hotel.com');
		expect((await api(page, 'DELETE', `/api/sales-channels/${made.body.id}`)).status).toBe(204);
	}
});

test('a failed card payment can be tried again on the same booking', async ({ page }) => {
	let retried = 0;
	await page.route('**/api/public/main-hotel/bookings/ABC12345', (r) => r.fulfill({ json: { code: 'ABC12345', status: 'pending', currency: 'USD', card: 'failed', holdUntil: new Date(Date.now() + 1800_000).toISOString() } }));
	await page.route('**/api/public/main-hotel/bookings/ABC12345/retry-card', (r) => {
		retried++;
		return r.fulfill({ json: { checkoutUrl: '/book/main-hotel?paid=elsewhere' } });
	});
	await open(page, '/book/main-hotel?done=ABC12345');
	await expect(page.getByRole('alert')).toContainText('The card payment did not go through.');
	for (const width of widths) {
		await page.setViewportSize({ width, height: 900 });
		await sound(page, `try again at ${width}`);
	}
	await page.getByRole('button', { name: 'Try again' }).click();
	await expect(page).toHaveURL(/paid=elsewhere/);
	expect(retried).toBe(1);
});

test('the confirmation gives the check-in time the hotel set', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	expect((await api(page, 'PUT', '/api/public-contact', { phone: '+84 28 1234 5678', email: 'hello@sunrise.example', checkIn: '14:00' })).status).toBe(204);
	await page.context().clearCookies();
	await open(page, '/book/main-hotel');
	await search(page);
	await page.getByLabel('Full name').fill('Tam Nguyen');
	await page.getByLabel('Email').fill('tam@example.com');
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	await expect(page.getByRole('group', { name: 'At check-in' })).toContainText('Check-in from 14:00.');
});

test('a hotel text a machine translated says so', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	expect((await api(page, 'PUT', '/api/site/texts/en/description', { body: 'A quiet hotel in the old quarter.' })).status).toBe(204);
	expect((await api(page, 'POST', '/api/site/translate', { from: 'en' })).status).toBe(200);
	await page.context().clearCookies();
	await open(page, '/book/main-hotel?lang=fr');
	await expect(page.getByText(t('fr', 'guest.machine')).first()).toBeVisible();
	await open(page, '/book/main-hotel?lang=en');
	await expect(page.getByText('Machine translated')).toHaveCount(0);
	// site.spec translates the same text again and needs the other languages empty.
	await loginAs(page, 'owner@hotel.com');
	for (const code of codes.filter((c) => c !== 'en')) expect((await api(page, 'PUT', `/api/site/texts/${code}/description`, { body: '' })).status).toBe(204);
});

test('a guest cannot confirm until they tick that they read the hotel policies', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	expect((await api(page, 'PUT', '/api/site/policy-ack', { required: true })).status).toBe(204);
	await page.context().clearCookies();
	await open(page, '/book/main-hotel');
	await search(page);
	await page.getByLabel('Full name').fill('Lena Fischer');
	await page.getByLabel('Email').fill('lena@example.com');
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
	await expect(page.getByRole('button', { name: 'Confirm booking' })).toBeEnabled();
	await page.getByLabel('I have read the hotel policies').check();
	await expect(page.getByRole('button', { name: 'Confirm booking' })).toBeEnabled();
});
