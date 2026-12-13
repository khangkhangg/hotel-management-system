import { expect, test, type Page } from '@playwright/test';
import { hotelToday, addDays, loginAs } from './auto-helpers';

// Today rows on a phone and a tablet: facts on few lines, same card height, no clipping.
const room = (id: string, number: string) => ({ id, number, floor: 1, status: 'clean', roomTypeId: 't', roomTypeName: 'Standard' });
const stay = (id: string, guest: string, roomId: string | null, from: string, to: string, status: string, balance: number, total: number) => ({
	id, reservationId: `r${id}`, code: id, status, guestName: guest, roomId, roomTypeId: 't', roomTypeName: 'Standard',
	from, to, adults: 1, children: 0, total, currency: 'VND', source: 'direct', balance, needsRegistration: false
});

async function mock(page: Page) {
	const today = await hotelToday(page);
	const data = {
		rooms: [room('a', '101'), room('b', '102'), room('c', '103')],
		stays: [
			stay('1', 'Fay Nguyen', 'a', addDays(today, -1), addDays(today, 2), 'checked_in', 0, 0),
			stay('2', 'Bo Tran', 'b', addDays(today, -1), addDays(today, 3), 'checked_in', 0, 500000),
			stay('3', 'Ana Reyes', null, today, addDays(today, 2), 'confirmed', 24000, 24000)
		]
	};
	await page.route('**/api/calendar?*', (r) => r.fulfill({ json: data }));
}

for (const width of [390, 744])
	test(`Today at ${width}: in-the-house cards put room and leaving on one line and are as tall as each other`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await loginAs(page, 'lan@hotel.com');
		await mock(page);
		await page.goto('/today');
		const rows = page.locator('section[aria-label^="In the house"] tbody tr');
		await expect(rows).toHaveCount(2, { timeout: 15000 });
		await page.waitForLoadState('networkidle');
		if (process.env.R9_DIR) await page.screenshot({ path: `${process.env.R9_DIR}/${process.env.R9_TAG ?? 'after'}-fd-today-house-${width}.png`, fullPage: true });
		const boxes = await rows.evaluateAll((trs) =>
			trs.map((tr) => {
				const r = tr.getBoundingClientRect();
				const where = [...tr.querySelectorAll('td')].find((td) => /Room 10\d/.test(td.textContent ?? '') && /Leaves/.test(td.textContent ?? ''));
				return { h: Math.round(r.height), hasWhere: !!where, buttons: tr.querySelectorAll('button:not(.open)').length };
			})
		);
		for (const b of boxes) expect(b.hasWhere).toBe(true);
		expect(Math.abs(boxes[0].h - boxes[1].h)).toBeLessThanOrEqual(1);
		const sw = await page.evaluate(() => document.documentElement.scrollWidth);
		expect(sw).toBeLessThanOrEqual(width);
	});

for (const width of [390, 744])
	test(`Today at ${width}: a guest who needs you has one quiet reason line`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await loginAs(page, 'lan@hotel.com');
		await mock(page);
		await page.goto('/today');
		const row = page.locator('section[aria-label^="Guests who need you"] tbody tr').first();
		await expect(row).toBeVisible();
		await expect(row.locator('li')).toHaveCount(0);
		const why = row.locator('.why');
		await expect(why).toContainText('No room yet.');
		const h = await why.evaluate((e) => e.getBoundingClientRect().height / parseFloat(getComputedStyle(e).lineHeight));
		expect(h).toBeLessThan(2.1);
	});

for (const width of [390, 744])
	test(`Today at ${width}: a person on shift is a name with a badge and one quiet line`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await loginAs(page, 'mai@hotel.com');
		await page.goto('/today');
		const rows = page.locator('section:has(h2:has-text("Working today")) tbody tr, [data-block] :is(section,div):has(> h2:has-text("Working today")) tbody tr');
		const first = rows.first();
		await expect(first).toBeVisible();
		await expect(first.locator('td[data-priority="detail"]:not(:empty)')).toHaveCount(1);
		const [name, badge] = await Promise.all([first.locator('td[data-priority="main"]').boundingBox(), first.locator('td[data-priority="status"]').boundingBox()]);
		expect(Math.abs(name!.y - badge!.y)).toBeLessThan(12);
	});

test('the hotel name in the top bar balances its lines', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 900 });
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/today');
	const wrap = await page.locator('.topbar .name').evaluate((e) => getComputedStyle(e).textWrap);
	expect(wrap).toMatch(/balance|pretty/);
});

for (const width of [390, 744])
	test(`Issues at ${width}: badges sit right of the room number and the buttons sit under the description`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await loginAs(page, 'mai@hotel.com');
		const ticket = { id: 't1', roomId: 'x', roomNumber: '204', floor: 2, description: 'Shower leaks and the floor stays wet all night', status: 'open', blocksFrom: null, blocksTo: null, resolution: '', hasPhoto: false, askedBy: 'Lan', stoppedBy: '', escalated: true, waitingMin: 30 };
		await page.route('**/api/maintenance-tickets', (r) => r.request().method() === 'GET' ? r.fulfill({ json: [ticket] }) : r.fallback());
		await page.goto('/issues');
		const row = page.locator('main table tbody tr').first();
		await expect(row).toBeVisible({ timeout: 15000 });
		if (process.env.R9_DIR) await page.screenshot({ path: `${process.env.R9_DIR}/${process.env.R9_TAG ?? 'after'}-fd-issues-${width}.png`, fullPage: true });
		const room = await row.locator('td[data-priority="main"]').boundingBox();
		const badges = await row.locator('.badges').boundingBox();
		const text = await row.locator('td[data-priority="detail"]', { hasText: 'Shower leaks' }).boundingBox();
		const buttons = row.getByRole('button', { name: /Stop selling tonight|Start|Close/ });
		expect(await buttons.count()).toBeGreaterThan(0);
		if (width < 640) {
			expect(Math.abs(room!.y + room!.height / 2 - (badges!.y + badges!.height / 2))).toBeLessThan(14);
			for (const b of await buttons.all()) {
				const box = (await b.boundingBox())!;
				expect(box.y).toBeGreaterThanOrEqual(text!.y + text!.height - 1);
				expect(box.x + box.width).toBeLessThanOrEqual(width);
				expect(box.height).toBeLessThan(60);
			}
		}
		expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
	});

test('Calendar: a one-night bar shows a whole short name on two lines, not "Pia No..."', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 900 });
	await loginAs(page, 'lan@hotel.com');
	const today = await hotelToday(page);
	const data = {
		blocks: [], holds: [], stopSells: [],
		rooms: [room('a', '101'), room('b', '102')],
		stays: [stay('1', 'Liam Chen', 'a', today, addDays(today, 1), 'confirmed', 0, 0), stay('2', 'Pia Novak', 'b', today, addDays(today, 1), 'confirmed', 0, 0)]
	};
	await page.route('**/api/calendar?*', (r) => r.fulfill({ json: data }));
	await page.goto('/calendar');
	await page.waitForLoadState('networkidle');
	const names = page.locator('.bar .name');
	await expect(names).toHaveCount(2, { timeout: 15000 });
	if (process.env.R9_DIR) await page.screenshot({ path: `${process.env.R9_DIR}/${process.env.R9_TAG ?? 'after'}-fd-calendar-1280.png` });
	for (const n of await names.all()) {
		const clipped = await n.evaluate((e) => e.scrollHeight > e.clientHeight + 1 || e.scrollWidth > e.clientWidth + 1);
		expect(clipped, await n.textContent()).toBe(false);
	}
});

test('Meals at 390: the tab rows are at most two, slots and Cook/Serve share one', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 900 });
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/meals');
	await expect(page.locator('main .segmented, main [role="tablist"]').first()).toBeVisible({ timeout: 15000 });
	if (process.env.R9_DIR) await page.screenshot({ path: `${process.env.R9_DIR}/${process.env.R9_TAG ?? 'after'}-mgr-meals-390.png`, fullPage: true });
	const ys = await page.locator('.segmented, [role="tablist"]').evaluateAll((els) =>
		els.filter((e) => (e as HTMLElement).offsetParent && e.getBoundingClientRect().height > 0).map((e) => Math.round(e.getBoundingClientRect().top / 20))
	);
	expect(new Set(ys).size).toBeLessThanOrEqual(2);
});

test('Setup at 390: the header says what it counts and a finished row is one compact line with a real Open button', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 900 });
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/setup');
	await expect(page.locator('#setup-progress')).toContainText('required steps', { timeout: 15000 });
	if (process.env.R9_DIR) await page.screenshot({ path: `${process.env.R9_DIR}/${process.env.R9_TAG ?? 'after'}-owner-setup-390.png`, fullPage: true });
	const done = page.locator('li.done');
	if ((await done.count()) > 0) {
		for (const li of await done.all()) expect((await li.boundingBox())!.height).toBeLessThan(96);
		const open = done.first().getByRole('link', { name: 'Open' });
		expect(await open.evaluate((e) => parseFloat(getComputedStyle(e).borderTopWidth))).toBeGreaterThan(0);
	}
	expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
});

for (const width of [390, 744])
	test(`Owner Today at ${width}: each night label is a count and one day line, and no line says "Last year" when it is the same every night`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await loginAs(page, 'owner@hotel.com');
		await page.goto('/today');
		const lis = page.locator('ol.bars li');
		await expect(lis).toHaveCount(14, { timeout: 15000 });
		if (process.env.R9_DIR) await page.screenshot({ path: `${process.env.R9_DIR}/${process.env.R9_TAG ?? 'after'}-owner-today-${width}.png`, fullPage: true });
		for (const day of await page.locator('ol.bars li .day:not(.lastyear)').all()) {
			const lines = await day.evaluate((e) => Math.round(e.getBoundingClientRect().height / parseFloat(getComputedStyle(e).lineHeight)));
			expect(lines, await day.textContent()).toBeLessThanOrEqual(1);
			const box = (await day.boundingBox())!;
			const li = (await day.locator('xpath=..').boundingBox())!;
			expect(box.x + box.width).toBeLessThanOrEqual(li.x + li.width + 2);
		}
		expect(await page.locator('.lastyear:visible').count()).toBe(0);
	});

test('Menu: a list longer than the screen has a fade at its foot', async ({ page }) => {
	await page.setViewportSize({ width: 744, height: 500 });
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/today');
	await page.getByRole('button', { name: /expand|menu/i }).first().click();
	const more = page.locator('nav.more');
	await expect(more).toBeVisible({ timeout: 15000 });
	expect(await more.evaluate((e) => e.scrollHeight > e.clientHeight)).toBe(true);
	expect(await more.evaluate((e) => getComputedStyle(e).backgroundImage)).toContain('linear-gradient');
	if (process.env.R9_DIR) await page.screenshot({ path: `${process.env.R9_DIR}/${process.env.R9_TAG ?? 'after'}-owner-menu-744x500.png` });
});

test('a long room suggestion wraps inside its button, never widening Today', async ({ page }) => {
	await page.setViewportSize({ width: 744, height: 1000 });
	await page.route('**/api/team/now', async (r) => {
		const people = (await (await r.fetch({ url: r.request().url().replace('team/now', 'colleagues?q=') })).json()) as { id: string }[];
		const now = (await (await r.fetch()).json()) as object;
		await r.fulfill({ json: { ...now, today: people.map((p) => ({ ...p, status: 'on_shift' })) } });
	});
	const tasks = [{ id: 't1', roomId: 'r1', roomNumber: '101', status: 'pending', assignedTo: null }];
	await page.route('**/api/housekeeping/tasks?*', (r) => r.fulfill({ json: tasks }));
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/today');
	const give = page.locator('.suggest li .button').first();
	await expect(give).toBeVisible({ timeout: 15000 });
	await give.evaluate((b) => (b.textContent = 'Give 12 rooms to Bao Tran Verwaltungsangestellte Verwaltungsangestellte'));
	expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
});
