import { expect, test, type Locator, type Page } from '@playwright/test';

async function open(page: Page, email: string, path: string) {
	await page.setViewportSize({ width: 390, height: 844 });
	expect((await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`)).status()).toBe(204);
	await page.goto(path);
}
const box = async (l: Locator) => (await l.boundingBox())!;
// the heading sits inside a bordered card
const carded = async (page: Page, name: RegExp) => {
	const h = page.getByRole('heading', { name });
	await expect(h).toBeVisible();
	expect(await h.evaluate((e) => getComputedStyle(e.closest('section, .meal') ?? e).borderTopWidth), String(name)).toBe('1px');
};
const flat = async (l: Locator) => expect(await l.evaluate((e) => getComputedStyle(e).borderTopWidth)).toBe('0px');


test('overview: headings inside cards, even tiles, equal quiet buttons, time under its change', async ({ page }) => {
	const alert = { id: 'a1', checkKind: 'refund_waiting', targetRole: 'owner', severity: 'warning', reason: { text: 'A refund waits.', facts: {} }, action: { kind: 'open', label: 'Review', params: { path: '/money/payments' } } };
	await page.route('**/api/alerts', (r) => r.fulfill({ json: [alert] }));
	const entry = { id: '1', at: '2026-12-01T10:00:00Z', actor: { id: 'u', name: 'Lan Vo', role: 'front_desk' }, viewAs: '', action: 'payment.recorded', target: { type: 'folio', id: 'f', label: 'card_terminal' }, before: null, after: null, reason: '', device: '' };
	await page.route('**/api/activity?*', (r) => r.fulfill({ json: { items: [entry] } }));
	await open(page, 'owner@hotel.com', '/');
	for (const name of [/^Needs your decision/, /^How the month/, /^Recent changes/]) await carded(page, name);

	const month = page.locator('section', { has: page.getByRole('heading', { name: /^How the month/ }) });
	await expect(month.locator('.tile')).toHaveCount(4);
	await flat(month.locator('.tile').first());
	const snooze = await box(page.getByRole('button', { name: /^Snooze/ }));
	const dismiss = await box(page.getByRole('button', { name: 'Dismiss' }));
	expect(Math.abs(snooze.width - dismiss.width)).toBeLessThan(2);
	expect(Math.abs(snooze.y - dismiss.y)).toBeLessThan(2);

	const item = page.getByRole('listitem').filter({ hasText: 'recorded a payment' });
	await expect(item).not.toContainText('payment for');
	const [said, when] = [await box(item.locator('span').first()), await box(item.locator('span.muted'))];
	expect(when.y - (said.y + said.height)).toBeLessThan(4);
	await page.screenshot({ path: 'test-results/phone-overview.png', fullPage: true });
});

test('group: totals and the table are cards, and the last lone tile spans the width', async ({ page }) => {
	await open(page, 'owner@hotel.com', '/group');
	await carded(page, /^Total in/);
	await carded(page, /^Compare properties/);
	const grid = page.locator('.tiles').first();
	await flat(grid.locator('.tile').first());
	expect((await box(grid.locator('.tile').last())).width).toBeGreaterThan((await box(grid)).width - 2);
	await page.screenshot({ path: 'test-results/phone-group.png', fullPage: true });
});

test('calendar: bookings without a room are full-width rows in one card', async ({ page }) => {
	await open(page, 'owner@hotel.com', '/calendar');
	await carded(page, /^Bookings without a room/);
	const tray = page.getByRole('region', { name: 'Bookings without a room' });
	const row = tray.getByRole('listitem').first().getByRole('button');
	expect((await box(row)).width).toBeGreaterThan((await box(tray)).width - 40);
	await flat(row);
	await page.screenshot({ path: 'test-results/phone-calendar.png', fullPage: true });
});

test('payments: dates reach the edge, tiles are evenly spaced, the links sit in the Due now card', async ({ page }) => {
	await open(page, 'owner@hotel.com', '/money/payments');
	const due = page.locator('.due');
	await expect(due.getByRole('link', { name: 'See who owes' })).toBeVisible();
	const card = await box(due);
	const to = await box(page.getByLabel('To', { exact: true }));
	expect(Math.abs(to.x + to.width - (card.x + card.width))).toBeLessThan(2);
	const gaps: number[] = await page.locator('.tiles > *').evaluateAll((all) => all.slice(1).map((e, i) => Math.round(e.getBoundingClientRect().top - all[i].getBoundingClientRect().bottom)));
	expect(new Set(gaps).size).toBe(1);
	await page.screenshot({ path: 'test-results/phone-payments.png', fullPage: true });
});

test('reports: the date fields reach the right edge', async ({ page }) => {
	await open(page, 'owner@hotel.com', '/money/reports');
	const stays = page.locator('#exports section');
	await stays.locator('summary').click();
	const dates = await box(stays.locator('.dates'));
	const to = await box(stays.getByLabel('To', { exact: true }));
	expect(Math.abs(to.x + to.width - (dates.x + dates.width))).toBeLessThan(2);
});

test('meals: heading in a card, switches on one row, full-width buttons, and no closing an empty meal', async ({ page }) => {
	await page.route(/\/api\/meals\/kitchen/, async (route) => {
		const res = await route.fetch();
		const meal = await res.json();
		await route.fulfill({ response: res, json: { ...meal, total: 0, included: 0, ordered: 0, waiting: 0, dishes: [], serving: [], closed: null, date: '2026-01-01' } });
	});
	await open(page, 'mai@hotel.com', '/meals');
	await carded(page, /0 portions/);
	const close = page.getByRole('button', { name: 'Close meal' });
	await expect(close).toBeDisabled();
	await expect(page.getByText('No portions to close.')).toBeVisible();
	const card = await box(page.locator('.meal'));
	const cook = await box(page.locator('.segmented', { hasText: 'Cook' }));
	expect(Math.abs(cook.y - (await box(page.locator('.segmented', { hasText: 'Lunch' }))).y)).toBeLessThan(2);
	const refresh = await box(page.getByRole('button', { name: 'Refresh' }));
	const last = await box(close);
	expect(Math.abs(refresh.x - card.x)).toBeLessThan(2);
	expect(Math.abs(last.x + last.width - (card.x + card.width))).toBeLessThan(2);
	await page.screenshot({ path: 'test-results/phone-meals.png', fullPage: true });
});
