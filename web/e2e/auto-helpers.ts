import { expect, type Browser, type FileChooser, type Locator, type Page } from '@playwright/test';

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

/** Books a stay for a new guest and returns its id. */
export async function book(page: Page, guest: string, from: string, to: string) {
	const types = (await api<{ id: string }[]>(page, 'GET', '/api/room-types')).body;
	const plans = (await api<{ id: string; roomTypeId: string; name: string }[]>(page, 'GET', '/api/rate-plans')).body;
	// The chain spec adds a plan with no prices; a booking needs one that has them.
	const plan = plans.find((p) => p.roomTypeId === types[0].id && !/chain/i.test(p.name)) ?? plans[0];
	const r = await api<{ id: string }>(page, 'POST', '/api/reservations', {
		guest: { name: guest, email: `${guest.toLowerCase().replace(/\W+/g, '.')}@example.com`, phone: '+84 90 000 0000' },
		rooms: [{ roomTypeId: types[0].id, ratePlanId: plan.id, from, to, adults: 2, children: 0 }]
	});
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
export async function selectRoom(page: Page, name = 'Select room') {
	const select = page.getByRole('button', { name, exact: true }).first();
	const fold = page.locator('[data-part="rates-fold"] > summary').first();
	await select.or(fold).first().waitFor();
	if (!(await select.isVisible())) await fold.click();
	await select.click();
}
