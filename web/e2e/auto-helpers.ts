import { expect, request, type Browser, type FileChooser, type Locator, type Page } from '@playwright/test';

/** The app's file button is a real button, so a test clicks it and answers the file chooser. */
export async function pickFile(page: Page, name: string, file: Parameters<FileChooser['setFiles']>[0]) {
	const chooser = page.waitForEvent('filechooser');
	await page.getByRole('button', { name, exact: true }).click();
	await (await chooser).setFiles(file);
}

/** Signs the page in as a seeded person through the test route. */
export async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

/** A signed-in page of one person, in its own browser context. */
export async function personPage(browser: Browser, baseURL: string | undefined, email: string, viewport = { width: 390, height: 900 }, serviceWorkers: 'allow' | 'block' = 'allow') {
	const ctx = await browser.newContext({ baseURL, viewport, serviceWorkers });
	const page = await ctx.newPage();
	await loginAs(page, email);
	return { ctx, page };
}

/** A call to the API as the person on the page: their cookies, the CSRF token and the property. */
export async function api<T = unknown>(page: Page, method: string, path: string, body?: unknown): Promise<{ status: number; body: T }> {
	const req = page.request;
	const props = (await (await req.get('/api/properties')).json()) as { id: string }[];
	const headers: Record<string, string> = { 'X-Property-Id': props[0].id, Accept: 'application/json' };
	if (method !== 'GET') headers['X-CSRF-Token'] = ((await (await req.get('/api/csrf')).json()) as { token: string }).token;
	const res = await req.fetch(path, { method, headers, data: body });
	const text = await res.text();
	return { status: res.status(), body: (text ? JSON.parse(text) : null) as T };
}

/** The hotel's date today, as the app shows it. */
export const hotelToday = (page: Page) => api<{ today: string }[]>(page, 'GET', '/api/properties').then((r) => r.body[0].today);

export function addDays(day: string, n: number) {
	return new Date(Date.parse(day) + n * 86_400_000).toISOString().slice(0, 10);
}

/** Adds a room of the first type as the manager and returns its number. The hotel has few rooms and specs share
 * one database, so a spec that needs a free room brings its own. */
export async function addRoom(floor = 1) {
	return asManager(async (mai) => {
		const types = (await api<{ id: string }[]>(mai, 'GET', '/api/room-types')).body;
		const number = String(900_000 + (Date.now() % 99_999)); // digits, as specs read a room number as \d+
		const made = await api(mai, 'POST', '/api/rooms', { roomTypeId: types[0].id, number, floor });
		expect(made.status, JSON.stringify(made.body)).toBeLessThan(300);
		return number;
	});
}

/** Sets tonight's price of the first type's Flexible plan, which other specs change. */
export async function setTonightPrice(price: number) {
	await asManager(async (mai) => {
		const types = (await api<{ id: string }[]>(mai, 'GET', '/api/room-types')).body;
		const plans = (await api<{ id: string; roomTypeId: string; name: string }[]>(mai, 'GET', '/api/rate-plans')).body;
		const plan = plans.find((p) => p.roomTypeId === types[0].id && p.name === 'Flexible')!;
		const set = await api(mai, 'PUT', '/api/price-grid', { changes: [{ ratePlanId: plan.id, date: await hotelToday(mai), price }] });
		expect(set.status, JSON.stringify(set.body)).toBeLessThan(300);
	});
}

/** Runs one call as the manager in a context of its own, so the page under test keeps its sign-in. */
async function asManager<T>(work: (mai: Page) => Promise<T>) {
	const own = await request.newContext({ baseURL: `http://127.0.0.1:${process.env.E2E_WEB_PORT ?? '5173'}` });
	const mai = { request: own } as unknown as Page;
	await loginAs(mai, 'mai@hotel.com');
	const result = await work(mai);
	await own.dispose();
	return result;
}

/** Picks a rate plan, which is a row of buttons or, once earlier specs have added plans, a list. */
export async function pickPlan(scope: Page | Locator, label: string | RegExp, name: string) {
	const list = scope.getByRole('combobox', { name: label });
	const chip = scope.getByRole('button', { name, exact: true });
	// One plan shows as a fact with nothing to press.
	const only = scope.getByRole('group', { name: label }).getByText(name, { exact: true });
	await list.or(chip).or(only).first().waitFor();
	if (await list.count()) await list.selectOption(name);
	else if (await chip.count()) await chip.click();
}

/** Fills a day, month and year date field with an ISO date. */
export async function fillDate(page: Page | Locator, label: string, iso: string) {
	const field = page.getByRole('group', { name: label });
	const [year, month, day] = iso.split('-').map(Number);
	await field.getByRole('combobox', { name: 'Day' }).selectOption(String(day));
	await field.getByRole('combobox', { name: 'Month' }).selectOption(String(month));
	await field.getByRole('combobox', { name: 'Year' }).selectOption(String(year));
}

/** Books a stay for a new guest and returns its id. */
export async function book(page: Page, guest: string, from: string, to: string) {
	const types = (await api<{ id: string }[]>(page, 'GET', '/api/room-types')).body;
	const plans = (await api<{ id: string; roomTypeId: string; name: string }[]>(page, 'GET', '/api/rate-plans')).body;
	// The chain spec adds a plan with no prices; a booking needs one that has them.
	const plan = plans.find((p) => p.roomTypeId === types[0].id && !/chain/i.test(p.name)) ?? plans[0];
	const send = () => api<{ id: string }>(page, 'POST', '/api/reservations', {
		guest: { name: guest, email: `${guest.toLowerCase().replace(/\W+/g, '.')}@example.com`, phone: '+84 90 000 0000' },
		rooms: [{ roomTypeId: types[0].id, ratePlanId: plan.id, from, to, adults: 2, children: 0 }]
	});
	let r = await send();
	if (r.status === 409) {
		await addRoom(); // the nights are full: earlier specs hold every room
		r = await send();
	}
	expect(r.status, JSON.stringify(r.body)).toBe(201);
	return r.body.id;
}

/** The details step asks a guest to tick that they read the hotel policies (on by default). */
export const tickPolicies = async (page: Page) => {
	// an earlier spec may have turned the hotel rules off, and then there is no box
	const box = page.getByLabel('I have read the hotel policies');
	if (await box.count()) await box.check();
};

/** Opens a booking from the Calendar tray. The tray folds to 5 rows as the database grows, so wait until it is drawn, then unfold it. */
export async function openTrayBooking(page: Page, name: RegExp) {
	const tray = page.getByRole('region', { name: 'Bookings without a room' });
	await expect(tray.getByRole('button').first()).toBeVisible();
	const more = tray.getByRole('button', { name: /^Show all/ });
	if (await more.count()) await more.click();
	await tray.getByRole('button', { name }).first().click();
}

/** Opens the shared date sheet on a guest page and picks the two days; the sheet stays open. */
export async function pickDays(page: Page, from: string, to: string, opener: string | RegExp = /^(Arrive|Change)/) {
	await page.getByRole('button', { name: opener }).first().click();
	for (const day of [from, to]) {
		const cell = page.locator(`[data-day="${day}"]`);
		for (let i = 0; i < 12 && !(await cell.count()); i++) await page.getByRole('button', { name: 'Next month' }).click();
		await cell.click();
	}
}

/** Picks the stay in the date sheet, runs `extra` on the open sheet (guests, rooms), and shows the rooms. */
export async function pickStay(
	page: Page,
	from: string,
	to: string,
	o: { opener?: string | RegExp; go?: string; extra?: (sheet: Locator) => Promise<void> } = {}
) {
	await pickDays(page, from, to, o.opener);
	const sheet = page.getByRole('dialog');
	await o.extra?.(sheet);
	await sheet.getByRole('button', { name: o.go ?? 'Show rooms' }).click();
}

/** Chooses the first room on a guest page. The classic theme folds the rates, so open the fold when the button is hidden. */
/** The first way to book on the page: a Select room button, or the folded rates that hold it. */
export const offers = (page: Page) => page.getByRole('button', { name: 'Select room', exact: true }).or(page.locator('[data-part="rates-fold"] > summary')).first();

export async function selectRoom(page: Page, name = 'Select room') {
	const select = page.getByRole('button', { name, exact: true }).first();
	const fold = page.locator('[data-part="rates-fold"] > summary').first();
	await select.or(fold).first().waitFor();
	if (!(await select.isVisible())) await fold.click();
	await select.click();
}
