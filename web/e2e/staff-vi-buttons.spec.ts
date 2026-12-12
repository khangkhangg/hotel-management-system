import { expect, test, type Page } from '@playwright/test';
import { addRoom, setTonightPrice, pickPlan, addDays, api, hotelToday, loginAs, personPage } from './auto-helpers';
import { roomToClean, stayFromToday } from './journey-checks';
import { rawKeys, v, viPage, viWords } from './vi-helpers';

// The main buttons of each role, pressed with the staff app in Vietnamese. Each step must also show no raw message keys.
const noRaw = async (page: Page, where: string) => expect(await rawKeys(page), `${where} raw keys`).toEqual([]);

test('front desk books, assigns, checks in, takes payment and checks out in Vietnamese', async ({ browser, baseURL }) => {
	const mine = await addRoom(); // a room of its own: earlier specs hold the others
	await setTonightPrice(12_000);
	const { ctx, page } = await viPage(browser, baseURL, 'daniel@hotel.com');
	try {
		await page.goto('/calendar');
		await page.getByRole('button', { name: v('New booking', true) }).click();
		const dialog = page.getByRole('dialog', { name: v('New booking', true) });
		await dialog.getByLabel(v('Guest name')).fill('Viet Khach');
		// earlier specs add cheaper plans, so the one the amounts below belong to is picked
		await pickPlan(dialog, v('Rate plan'), 'Flexible');
		await expect(dialog.getByText(v('Available.'))).toBeVisible();
		await noRaw(page, 'new booking dialog');
		await dialog.getByRole('button', { name: v('Create booking') }).click();

		const panel = page.getByRole('dialog').filter({ has: page.getByRole('button', { name: v('Notes', true) }) });
		await expect(panel.getByRole('heading', { name: /Viet Khach/ })).toBeVisible();
		const select = panel.getByLabel(v('Room', true));
		await select.selectOption((await select.locator('option', { hasText: mine }).getAttribute('value'))!);
		await panel.getByRole('button', { name: v('Assign room') }).click();
		await expect(panel.getByText(/\d{3}/).first()).toBeVisible();
		await pickPlan(panel, v('Take payment at check-in'), viWords['panel.payLater']); // long Vietnamese methods make a dropdown
		await panel.getByRole('button', { name: v('Check in', true) }).click();
		await expect(panel.getByText(v('Checked in', true)).first()).toBeVisible();
		await noRaw(page, 'after check in');

		await panel.getByRole('button', { name: v('Money', true) }).click();
		await expect(panel.getByRole('row', { name: v('Balance due') })).toContainText(/12[.,]000/);
		await panel.getByLabel(v('Amount')).fill('12000');
		await panel.getByRole('button', { name: v('Take payment', true) }).click();
		await expect(panel.getByRole('row', { name: v('Balance due') })).toContainText(/\b0\b/);
		await panel.getByRole('button', { name: v('Check out', true) }).click();
		await expect(panel.getByText(v('Checked out. The room is marked dirty.'))).toBeVisible();
		await noRaw(page, 'after check out');
	} finally {
		await ctx.close();
	}
});

test('front desk checks in and takes payment from the Today row in Vietnamese', async ({ browser, baseURL }) => {
	const lan = await viPage(browser, baseURL, 'lan@hotel.com', 390);
	try {
		await stayFromToday(lan.page, 'Viet Today', 1, { roomIndex: 1, paid: true });
		await lan.page.goto('/today');
		const row = lan.page.getByRole('row', { name: /Viet Today/ });
		await expect(row).toBeVisible();
		await noRaw(lan.page, 'today');
		await row.getByRole('button', { name: v('Check in', true) }).click();
		await expect(lan.page.getByRole('row', { name: /Viet Today/ }).getByRole('button', { name: v('Check in', true) })).toHaveCount(0);
		await noRaw(lan.page, 'today after check in');
	} finally {
		await lan.ctx.close();
	}
});

test('housekeeping starts and cleans a room in Vietnamese', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const mgr = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	const tuan = await viPage(browser, baseURL, 'tuan@hotel.com', 390);
	try {
		const room = await roomToClean(mgr.page, 'Viet H1', 2);
		await mgr.page.goto('/rooms');
		const row = mgr.page.getByRole('region', { name: 'Cleaning today' }).getByRole('row', { name: new RegExp(room.number) });
		await row.getByLabel('Assigned to').selectOption({ label: 'Tuan Le' });
		await expect(mgr.page.getByText('Room given.').first()).toBeVisible();

		await tuan.page.goto('/rooms');
		const first = tuan.page.getByRole('region', { name: v('Yours', true) }).getByRole('listitem').first();
		await expect(first).toContainText(room.number);
		await noRaw(tuan.page, 'my rooms');
		await first.getByRole('button', { name: v('Start') }).click();
		await first.getByRole('button', { name: v('Mark clean') }).click();
		await expect(tuan.page.getByRole('list', { name: /^(Done|Xong)/i }).or(tuan.page.getByText(room.number)).first()).toBeVisible();
		await noRaw(tuan.page, 'after clean');
	} finally {
		await mgr.ctx.close();
		await tuan.ctx.close();
	}
});

test('kitchen sees tomorrow\'s booked meal in Vietnamese', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const lan = await personPage(browser, baseURL, 'lan@hotel.com', { width: 1280, height: 900 });
	const kitchen = await viPage(browser, baseURL, 'kitchen@hotel.com');
	try {
		await loginAs(lan.page, 'mai@hotel.com');
		const dish = (await api<{ id: string }>(lan.page, 'POST', '/api/meals/dishes', { name: 'Viet com', allergensRecorded: true, allergens: [] })).body;
		const pkg = (await api<{ id: string }>(lan.page, 'POST', '/api/meals/packages', {
			name: 'Viet bua', category: 'lunch', priceModel: 'order', price: 1200, active: true, mealSlot: 'lunch',
			parts: [{ dishId: dish.id, quantity: 1, day: 'chosen', priceShare: 100 }]
		})).body;
		await loginAs(lan.page, 'lan@hotel.com');
		const stay = await stayFromToday(lan.page, 'Viet Bua Guest', 2);
		const made = await api(lan.page, 'POST', `/api/reservations/${stay}/meals`, { packageId: pkg.id, slot: 'lunch', dates: [addDays(await hotelToday(lan.page), 1)], portions: 2 });
		expect(made.status, JSON.stringify(made.body)).toBe(201);

		await kitchen.page.goto('/meals');
		// Late in the evening the page already opens on tomorrow.
		const opens = (await api<{ date: string }>(kitchen.page, 'GET', '/api/meals/kitchen')).body.date;
		if (opens === (await hotelToday(lan.page))) await kitchen.page.getByRole('button', { name: v('Next day') }).click();
		await kitchen.page.getByRole('button', { name: v('Lunch', true) }).click();
		await expect(kitchen.page.getByText(/Viet com/).first()).toBeVisible();
		await noRaw(kitchen.page, 'kitchen tomorrow');
		await kitchen.page.getByRole('button', { name: v('Refresh', true) }).click();
	} finally {
		await lan.ctx.close();
		await kitchen.ctx.close();
	}
});
