// The browser checks every self check-in theme passes. Each theme has one journeys-checkin-<name>.spec.ts that calls checkCheckin.
import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Browser, type Page } from '@playwright/test';
import ar from '../messages/guest.ar.json' with { type: 'json' };
import en from '../messages/guest.en.json' with { type: 'json' };
import { addDays, api, book, hotelToday, personPage } from './auto-helpers';

const words: Record<string, Record<string, string>> = { en, ar };
const slug = 'main-hotel';

/** Turns self check-in on for the hotel and pairs a tablet: the tablet page holds the device cookie afterwards. */
export async function pairTablet(owner: Page, tablet: Page) {
	expect((await api(owner, 'PUT', '/api/kiosk/settings', { enabled: true, rules: 'Please leave your room by 12:00.\nNo smoking in rooms.', keyText: 'At the front desk', wifiName: 'MainHotel-Guest', wifiPassword: 'sample-2026', breakfast: '07:00 to 10:00' })).status).toBe(200);
	const made = await api<{ code: string }>(owner, 'POST', '/api/kiosk/pairing-codes', { name: 'Lobby iPad' });
	expect(made.status).toBe(200);
	const csrf = ((await (await tablet.request.get('/api/csrf')).json()) as { token: string }).token;
	const paired = await tablet.request.post(`/api/public/${slug}/kiosk/pair`, { data: { code: made.body.code }, headers: { 'X-CSRF-Token': csrf } });
	expect(paired.status()).toBe(204);
}

/** A stay for 2 adults that starts today, so the tablet may take it. Returns the booking code and the booker's names. */
export async function stayForTablet(owner: Page, tag: string) {
	const today = await hotelToday(owner);
	const id = await book(owner, `Journey Kiosk${tag}`, today, addDays(today, 1));
	const stay = await api<{ code: string }>(owner, 'GET', `/api/reservations/${id}`);
	return { id, code: stay.body.code, lastName: `Kiosk${tag}`, first: 'Journey' };
}

const escape = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

/** The screen is calm: no sideways scroll, no axe violation, every touch target 44px or more and no text under 16px. */
async function sound(page: Page, where: string) {
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => undefined))));
	// KIOSK_SHOTS=<folder> keeps a picture of every screen, to put beside the design boards
	if (process.env.KIOSK_SHOTS) await page.screenshot({ path: `${process.env.KIOSK_SHOTS}/${where.replace(/\s+/g, '-')}.png` });
	const wide = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
	expect.soft(wide, `${where}: sideways scroll`).toBeLessThanOrEqual(0);
	const violations = (await new AxeBuilder({ page }).analyze()).violations.map((v) => `${v.id} ${v.nodes[0]?.target}`);
	expect.soft(violations, `${where}: axe`).toEqual([]);
	const small = await page.evaluate(() =>
		[...document.querySelectorAll<HTMLElement>('a[href], button, input:not([type=hidden]), select, textarea, summary')]
			.filter((el) => el.checkVisibility({ visibilityProperty: true }))
			.map((el) => {
				const box = (el.matches('input[type=checkbox], input[type=radio]') ? (el.closest('label') ?? el) : el).getBoundingClientRect();
				return { what: `${el.tagName} ${(el.textContent || el.getAttribute('aria-label') || '').trim().slice(0, 30)}`, w: Math.round(box.width), h: Math.round(box.height) };
			})
			.filter((x) => x.w < 44 || x.h < 44)
	);
	expect.soft(small, `${where}: targets under 44px`).toEqual([]);
	const tiny = await page.evaluate(() =>
		[...document.querySelectorAll<HTMLElement>('[data-part="kiosk"] *')]
			.filter((el) => [...el.childNodes].some((n) => n.nodeType === 3 && n.textContent?.trim()) && parseFloat(getComputedStyle(el).fontSize) < 16)
			.map((el) => el.textContent?.trim().slice(0, 30))
	);
	expect.soft(tiny, `${where}: text under 16px`).toEqual([]);
}

async function fillGuest(page: Page, w: (k: string) => string, name: string, doc: string) {
	const label = (key: string) => new RegExp(`^${escape(w(`reg.${key}`))}( \\*)?$`);
	const form = page.locator('[data-part="id-form"]');
	await form.getByLabel(label('fullName')).fill(name);
	await form.getByLabel(label('dateOfBirth')).fill('1990-04-02');
	await form.getByLabel(label('sex')).selectOption('female');
	await form.getByLabel(label('nationality')).fill('DE');
	await form.getByLabel(label('documentType')).selectOption('passport');
	await form.getByLabel(label('documentNumber')).fill(doc);
	// whatever else this hotel's country asks for
	for (const key of ['documentExpiry', 'visaExpiry', 'entryDate']) {
		const field = form.getByLabel(label(key));
		if (await field.count()) await field.fill('2031-01-01');
	}
	for (const key of ['visaType', 'portOfEntry', 'purposeOfStay']) {
		const field = form.getByLabel(label(key));
		if (await field.count()) await field.fill('X');
	}
}

/** Runs the whole flow once, at one size and in one language, and checks every screen on the way. */
async function flow(browser: Browser, baseURL: string, owner: Page, themeName: string, lang: 'en' | 'ar', size: { width: number; height: number }, tag: string) {
	const w = (key: string) => words[lang][key] ?? en[key as keyof typeof en];
	const k = (key: string, p: Record<string, string> = {}) => w(`guest.kiosk.${key}`).replace(/\{(\w+)\}/g, (_, n) => p[n] ?? `{${n}}`);
	const ctx = await browser.newContext({ baseURL, viewport: size });
	const page = await ctx.newPage();
	const elsewhere: string[] = [];
	page.on('request', (r) => {
		const u = new URL(r.url());
		if (u.protocol.startsWith('http') && u.host !== new URL(baseURL).host) elsewhere.push(r.url());
	});
	const where = (s: string) => `${themeName} ${lang} ${size.width}x${size.height} ${s}`;
	let booked = '';
	try {
		await pairTablet(owner, page);
		const stay = await stayForTablet(owner, tag);
		booked = stay.id;
		await page.goto(`/book/${slug}`);
		await page.goto(`/book/${slug}/kiosk?preview=1&theme=${themeName}`);
		await expect(page.locator('html')).toHaveAttribute('data-theme', themeName);
		await page.getByRole('button', { name: lang === 'ar' ? 'العربية' : 'English' }).click();
		await expect(page.locator('[data-part="kiosk"]')).toHaveAttribute('dir', lang === 'ar' ? 'rtl' : 'ltr');
		await sound(page, where('welcome'));

		await page.getByRole('button', { name: k('welcome.start') }).click();
		await page.getByLabel(k('find.code')).fill(stay.code);
		await page.getByLabel(k('find.lastName')).fill(stay.lastName);
		await sound(page, where('find'));
		await page.getByRole('button', { name: k('find.submit') }).click();
		await expect(page.getByRole('heading', { name: k('confirm.title', { name: stay.first }) })).toBeVisible();
		await sound(page, where('confirm'));
		await expect(page.getByText(stay.lastName)).toHaveCount(0); // the last name never reaches a shared screen
		await page.getByRole('button', { name: k('confirm.yes') }).click();

		await expect(page.getByRole('heading', { name: k('guests.details', { n: '1' }) })).toBeVisible();
		await sound(page, where('guests'));
		await fillGuest(page, w, 'Anna Meyer', 'C01X00T47');
		await page.getByRole('button', { name: k('guests.save', { n: '1' }) }).click();
		await expect(page.getByRole('heading', { name: k('guests.details', { n: '2' }) })).toBeVisible();
		await fillGuest(page, w, 'Ben Meyer', 'D22');
		await page.getByRole('button', { name: k('guests.save', { n: '2' }) }).click();
		await page.getByRole('button', { name: k('guests.continue') }).click();

		await expect(page.getByRole('heading', { name: k('sign.rules') })).toBeVisible();
		await sound(page, where('sign'));
		await page.getByLabel(k('sign.consent')).check({ force: true }); // the label's wider hit area lies over the box
		const box = (await page.locator('canvas[data-part="pad"]').boundingBox())!;
		await page.mouse.move(box.x + box.width * 0.2, box.y + box.height * 0.5);
		await page.mouse.down();
		await page.mouse.move(box.x + box.width * 0.5, box.y + box.height * 0.2, { steps: 8 });
		await page.mouse.move(box.x + box.width * 0.8, box.y + box.height * 0.7, { steps: 8 });
		await page.mouse.up();
		await page.getByRole('button', { name: k('sign.submit') }).click();

		await expect(page.getByRole('heading', { name: k('pay.title') })).toBeVisible();
		await sound(page, where('pay'));
		await page.getByRole('button', { name: k('pay.desk') }).click();

		await expect(page.getByRole('heading', { name: k('done.title') })).toBeVisible();
		await sound(page, where('done'));

		// The tablet keeps no guest data: nothing in the browser's stores, and nothing sent to another host.
		const stores = await page.evaluate(async () => ({ local: Object.keys(localStorage), session: Object.keys(sessionStorage), idb: (await indexedDB.databases?.())?.length ?? 0 }));
		expect(stores, where('browser storage')).toEqual({ local: [], session: [], idb: 0 });
		expect(elsewhere, where('requests to another host')).toEqual([]);

		await Promise.all([page.waitForEvent('load'), page.getByRole('button', { name: k('done.clear') }).click()]); // the page loads again, so memory is cleared
		await expect(page.getByRole('button', { name: en['guest.kiosk.welcome.start'] })).toBeVisible();
		await page.goBack();
		await page.goForward();
		const body = await page.locator('body').innerText();
		for (const secret of ['Anna', 'Ben', stay.first, stay.lastName, 'C01X00T47', 'sample-2026']) expect(body, where(`after Done and Back, shows ${secret}`)).not.toContain(secret);
	} finally {
		if (booked) await api(owner, 'POST', `/api/reservations/${booked}/cancel`, {}); // frees the room for the next run
		await ctx.close();
	}
}

/** The whole flow in English and Arabic at both tablet sizes, for the given theme. `page` is any page of the test. */
export async function checkCheckin(page: Page, themeName: string) {
	const browser = page.context().browser()!;
	const baseURL = test.info().project.use.baseURL!;
	const owner = await personPage(browser, baseURL, 'owner@hotel.com', { width: 1280, height: 900 });
	try {
		let n = 0;
		for (const lang of ['en', 'ar'] as const)
			for (const size of [{ width: 820, height: 1180 }, { width: 1180, height: 820 }]) {
				await owner.page.request.get('/api/test/clear-limits');
				await flow(browser, baseURL, owner.page, themeName, lang, size, `${themeName}${lang}${n++}${Date.now().toString(36).slice(-3)}`.replace(/[^a-z0-9]/gi, ''));
			}
	} finally {
		await owner.ctx.close();
	}
}
