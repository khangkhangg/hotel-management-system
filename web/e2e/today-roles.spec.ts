import { expect, test, type Page } from '@playwright/test';
import { loginAs } from './auto-helpers';

// Each role's Today starts with that role's decision (docs/personas.md section 3).
const roles = [
	{ email: 'owner@hotel.com', name: 'owner', first: 'needs' },
	{ email: 'mai@hotel.com', name: 'manager', first: 'needs' },
	{ email: 'lan@hotel.com', name: 'front desk', first: 'needs' },
	{ email: 'tuan@hotel.com', name: 'housekeeping', first: 'rooms' },
	{ email: 'rita@hotel.com', name: 'revenue', first: 'prices' }
];

const item = (n: number, kind = 'risky_booking') => ({
	kind, id: 'i' + n, subject: `Item ${n}`, detail: 'Above the limit', role: 'owner',
	waitingMinutes: 10 + n, pastTarget: false, money: 1000 * n, owner: null, suggested: null
});
const now = (items: unknown[]) => ({
	asOf: new Date().toISOString(), waiting: items.length, pastTarget: 0, onShift: 2, scheduled: 4,
	groups: items.length ? [{ role: 'owner', items, nobodyOnDuty: false }] : [], rooms: [], housekeepers: [], today: [], off: [], office: [], roles: {}
});

/** The role's Today, or a skip when the shell does not give that role the screen yet (Task 1 owns nav.ts). */
async function openToday(page: Page, email: string) {
	await loginAs(page, email);
	// A manager's Decisions list is left out when empty, so one waiting decision keeps the block order under test.
	await page.route('**/api/alerts', (r) => r.fulfill({ json: [{ id: 'a1', checkKind: 'price_exception', severity: 'warning', reason: { text: 'A price above the limit' }, action: null, targetRole: 'manager' }] }));
	await page.goto('/today');
	const denied = page.getByRole('heading', { name: 'You cannot open Today' });
	await page.locator('main [data-block]').or(denied).first().waitFor();
	const gated = await denied.isVisible();
	test.fixme(gated, 'the shell does not open Today to this role yet (nav.ts, Task 1)');
}

// The demo hotel has a refund waiting, which is its own list above the owner's other decisions.
const noRefunds = (page: import('@playwright/test').Page) => page.route('**/api/payments?*', (route) => route.fulfill({ json: { payments: [], totals: {}, pendingRefunds: [] } }));

for (const r of roles) {
	test(`${r.name}: the first block on Today is the decision`, async ({ page }) => {
		await openToday(page, r.email);
		const first = page.locator('main [data-block]').first();
		await expect(first).toBeVisible();
		await expect(first).toHaveAttribute('data-block', r.first);
	});
}

test('owner: needs you lists decisions only and counts the desk in one line', async ({ page }) => {
	await noRefunds(page);
	await page.route('**/api/team/now', (route) => route.fulfill({
		json: now([item(1), item(2, 'price_exception'), { ...item(3, 'chat'), role: 'front_desk', subject: 'Reply to Jun Park' }, item(4, 'refund')])
	}));
	await openToday(page, 'owner@hotel.com');
	const needs = page.locator('[data-block="needs"]');
	await expect(needs.getByRole('heading', { name: 'Needs you (2)' })).toBeVisible();
	await expect(needs).not.toContainText('Reply to Jun Park');
	await expect(needs).not.toContainText('Item 4'); // refunds have their own list above, so they are not repeated here
	await expect(page.getByText('Front desk has 1 waiting')).toBeVisible();
});

test('owner: nothing waiting says so', async ({ page }) => {
	await noRefunds(page);
	await page.route('**/api/team/now', (route) => route.fulfill({ json: now([]) }));
	await openToday(page, 'owner@hotel.com');
	await expect(page.locator('[data-block="needs"]').getByText('Nothing needs you')).toBeVisible();
});

test('owner: a long list shows five rows and Show all', async ({ page }) => {
	await noRefunds(page);
	await page.route('**/api/team/now', (route) => route.fulfill({ json: now(Array.from({ length: 12 }, (_, i) => item(i + 1))) }));
	await openToday(page, 'owner@hotel.com');
	const needs = page.locator('[data-block="needs"]');
	await expect(needs.getByRole('row')).toHaveCount(6); // header plus five
	await needs.getByRole('button', { name: 'Show all 12' }).click();
	await expect(needs.getByRole('row')).toHaveCount(13);
});

test('owner: loading shows skeleton rows, then the screen', async ({ page }) => {
	await page.route('**/api/team/now', async (route) => {
		await new Promise((r) => setTimeout(r, 1500));
		await route.fulfill({ json: now([item(1)]) });
	});
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/today');
	await expect(page.locator('main [data-block="loading"]')).toBeVisible();
	await expect(page.getByRole('heading', { name: 'Needs you (1)' })).toBeVisible();
});

test('owner: a failed load says what failed and offers Try again', async ({ page }) => {
	await page.route('**/api/team/now', (route) => route.fulfill({ status: 500, json: { error: 'server_error' } }));
	await openToday(page, 'owner@hotel.com');
	await expect(page.getByRole('alert')).toContainText(/today/i);
	await expect(page.getByRole('button', { name: 'Try again' })).toBeVisible();
});

for (const width of [1280, 744, 390]) {
	for (const dir of ['ltr', 'rtl']) {
		test(`owner at ${width}px ${dir}: nothing scrolls sideways, buttons are 44px on the phone`, async ({ page }) => {
			await page.setViewportSize({ width, height: 900 });
			// A waiting refund brings a list with a row to open, which no earlier spec has to leave behind.
			await page.route('**/api/payments?*', (route) => route.fulfill({ json: { payments: [], totals: {}, pendingRefunds: [{ id: 'f1', code: 'VQ1', guestName: 'Refund Guest', amount: 500000, reason: 'Unhappy', currency: 'VND' }] } }));
			await page.route('**/api/team/now',(route) => route.fulfill({ json: now(Array.from({ length: 6 }, (_, i) => item(i + 1))) }));
			await openToday(page, 'owner@hotel.com');
			await page.evaluate((d) => (document.documentElement.dir = d), dir);
			await expect(page.getByRole('heading', { name: 'Needs you (6)' })).toBeVisible();
			const out = await page.evaluate(() => ({
				sideways: document.documentElement.scrollWidth > document.documentElement.clientWidth,
				short: [...document.querySelectorAll<HTMLElement>('main button, main a.button')].filter((b) => b.offsetParent && b.getBoundingClientRect().height < 43.5).map((b) => `${b.getBoundingClientRect().height}px ${b.outerHTML}`)
			}));
			expect(out.sideways).toBe(false);
			if (width === 390) expect(out.short).toEqual([]);
		});
	}
}

test('manager: needs you comes before the lists of the day', async ({ page }) => {
	await openToday(page, 'mai@hotel.com');
	const blocks = await page.locator('main [data-block]').evaluateAll((els) => els.map((e) => e.getAttribute('data-block')));
	expect(blocks[0]).toBe('needs');
});

test('the desk sees each leaving guest with the room and the leave time', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	const today = new Date().toLocaleDateString('en-CA'); // the hotel's day, not UTC
	const stay = (n: string, status: string, balance: number) => ({ id: 's' + n, reservationId: 'r' + n, code: 'C' + n, status, guestName: 'Guest ' + n, roomId: 'room' + n, roomTypeId: 't', roomTypeName: 'Deluxe', from: '2026-01-01', to: today, adults: 1, children: 0, total: 1000, currency: 'USD', source: 'direct', balance });
	const rooms = ['101', '102'].map((n) => ({ id: 'room' + n, number: n, floor: 1, status: 'clean', roomTypeId: 't', roomTypeName: 'Deluxe' }));
	await page.route('**/api/calendar**', (route) => route.fulfill({ json: { rooms, stays: [stay('101', 'checked_out', 0), stay('102', 'checked_in', 5000)], checkoutCutoff: '11:30' } }));
	await page.goto('/today');
	const block = page.getByRole('region', { name: 'Leaving today (2)' });
	await expect(block.getByText('Room 102, Guest 102')).toBeVisible();
	await expect(block.getByText('Leaves 11:30')).toBeVisible();
	// A guest who left and owes nothing is counted in the line, not listed (a wall of 40 rows hid the page).
	await expect(block.getByText('Room 101, Guest 101')).toHaveCount(0);
	await expect(block.getByText('Leaving today: 1 of 2 gone, 1 still here.')).toBeVisible();
});

test('housekeeping Today names the planned shift, and an off day hides the rooms', async ({ page }) => {
	await loginAs(page, 'tuan@hotel.com');
	const today = new Date().toLocaleDateString('en-CA');
	const duty = { timeZone: 'Asia/Ho_Chi_Minh', today, shift: null };
	await page.route('**/api/duty/me', (route) => route.fulfill({ json: duty }));
	const plan = (shifts: unknown[]) => page.route('**/api/schedule/mine**', (route) => route.fulfill({ json: { published: true, shifts } }));
	await plan([{ id: 's', userId: 'u', day: today, start: 0, end: 1, team: 'housekeeping' }]);
	await page.goto('/today');
	await expect(page.getByText('Your shift ended at 00:01.')).toBeVisible();
	await page.unroute('**/api/schedule/mine**');
	await plan([]);
	await page.goto('/today');
	await expect(page.getByText('You are off today.')).toBeVisible();
	await expect(page.getByRole('heading', { name: /^Your rooms/ })).toHaveCount(0);
});

test('revenue: a price row opens its reasons in a side panel', async ({ page }) => {
	await loginAs(page, 'rita@hotel.com');
	const date = new Date(Date.now() + 864e5).toLocaleDateString('en-CA');
	const s = { date, ratePlanId: 'p', ratePlanName: 'Flexible', roomType: 'Deluxe', current: 100000, price: 110000, occupancy: 0.9, competitor: 120000, reasons: ['Occupancy is 90 percent, so the price goes up 10 percent.'], held: '', sold: 9, floor: 80000, ceiling: 150000 };
	await page.route('**/api/price-suggestions**', (route) => route.fulfill({ json: [s] }));
	await page.goto('/today');
	await page.getByRole('button', { name: 'Why' }).click();
	const panel = page.getByRole('dialog', { name: /Why this price: Deluxe/ });
	await expect(panel.getByText('Occupancy is 90 percent, so the price goes up 10 percent.')).toBeVisible();
	await expect(panel.getByText(/Competitors charge .* that night/)).toBeVisible();
	await expect(panel.getByText(/Allowed range/)).toBeVisible();
});
