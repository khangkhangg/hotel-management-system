import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers';

// Wave 2 Task 3, the rows that were open: confidence, panels, clock fixes, groups, popovers, offline.

const date = () => new Date(Date.now() + 864e5).toLocaleDateString('en-CA');

test('revenue: each price change shows how much evidence is behind it', async ({ page }) => {
	await loginAs(page, 'rita@hotel.com');
	const s = (confidence: string, ratePlanId: string) => ({
		date: date(), ratePlanId, ratePlanName: 'Flexible', roomType: 'Deluxe', current: 100000, price: 105000, occupancy: 0.9,
		competitor: null, reasons: ['Occupancy is 90 percent, so the price goes up 5 percent.'], held: '', sold: 9, floor: null, ceiling: null, confidence,
	});
	await page.route('**/api/price-suggestions**', (route) => route.fulfill({ json: [s('high', 'p1'), s('low', 'p2')] }));
	await page.goto('/today');
	const rows = page.getByRole('row');
	await expect(rows.filter({ hasText: 'Deluxe' }).first().getByText('High', { exact: true })).toBeVisible();
	await expect(rows.filter({ hasText: 'Deluxe' }).nth(1).getByText('Low', { exact: true })).toBeVisible();
	await expect(page.getByRole('columnheader', { name: 'Confidence' })).toBeVisible();
});

const ownerNow = (items: unknown[]) => ({
	asOf: new Date().toISOString(), waiting: items.length, pastTarget: 0, onShift: 2, scheduled: 4,
	groups: items.length ? [{ role: 'owner', items, nobodyOnDuty: false }] : [], rooms: [], housekeepers: [], today: [], off: [], office: [], roles: {},
});
const row = { kind: 'refund', id: 'r1', subject: 'Pham Linh', detail: 'Left early, the room was not ready', role: 'owner', waitingMinutes: 12, pastTarget: false, money: 450000, owner: null, suggested: null };

test('owner: a waiting refund opens a panel with the reason, and can be approved there', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	let waiting = [{ id: row.id, code: 'AB12', guestName: row.subject, amount: row.money, reason: row.detail, currency: 'USD' }];
	await page.route('**/api/team/now', (route) => route.fulfill({ json: ownerNow([]) }));
	await page.route('**/api/payments?*', (route) => route.fulfill({ json: { payments: [], totals: {}, pendingRefunds: waiting } }));
	let approved = '';
	await page.route('**/api/refunds/r1/approve', (route) => { approved = route.request().method(); waiting = []; return route.fulfill({ status: 204 }); });
	await page.goto('/today');
	await page.getByRole('button', { name: 'Pham Linh (AB12)' }).click();
	const panel = page.getByRole('dialog', { name: /Refund for Pham Linh/ });
	await expect(panel.getByText('Left early, the room was not ready')).toBeVisible();
	await expect(panel.getByRole('button', { name: 'Reject' })).toBeVisible();
	expect(approved).toBe('');
	await panel.getByRole('button', { name: 'Approve $4,500.00' }).click();
	await expect(panel).toHaveCount(0);
	expect(approved).toBe('POST');
	await expect(page.getByText('Nothing needs you')).toBeVisible();
});

test('owner: a price change outside the safe range opens a panel with its reasons and can be applied', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.route('**/api/team/now', (route) => route.fulfill({ json: ownerNow([]) }));
	const big = { date: date(), ratePlanId: 'p9', ratePlanName: 'Flexible', roomType: 'Suite', current: 100000, price: 130000, occupancy: 0.95,
		competitor: 150000, reasons: ['Occupancy is 95 percent, so the price goes up 10 percent.'], held: '', confidence: 'high', sold: 9, floor: 80000, ceiling: 200000 };
	await page.route('**/api/price-suggestions?**', (route) => route.fulfill({ json: [big] }));
	let applied = '';
	await page.route('**/api/price-suggestions/apply', (route) => { applied = route.request().postData() ?? ''; return route.fulfill({ status: 204 }); });
	await page.goto('/today');
	await page.getByRole('button', { name: /Open price/ }).click();
	const panel = page.getByRole('dialog', { name: /Price for Suite/ });
	await expect(panel.getByText('Occupancy is 95 percent, so the price goes up 10 percent.')).toBeVisible();
	await panel.getByRole('button', { name: /^Apply/ }).click();
	await expect(panel).toHaveCount(0);
	expect(JSON.parse(applied).changes[0]).toMatchObject({ ratePlanId: 'p9', price: 130000 });
});

test('desk: a waiting chat opens a message panel, the guest words are there and a reply is sent without leaving Today', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	const lastAt = new Date(Date.now() - 20 * 60000).toISOString();
	await page.route('**/api/messages', (route) => route.fulfill({ json: [{ reservationId: 'r1', code: 'C1', guest: 'Jun Park', last: 'Can we check in early?', lastSender: 'guest', lastAt, unread: 1 }] }));
	let thread = [{ sender: 'guest', body: 'Can we check in early?', createdAt: lastAt }];
	await page.route('**/api/reservations/r1/messages', (route) => {
		if (route.request().method() === 'GET') return route.fulfill({ json: thread });
		thread = [...thread, { sender: 'staff', body: JSON.parse(route.request().postData()!).body, createdAt: new Date().toISOString() }];
		return route.fulfill({ status: 201, json: {} });
	});
	await page.goto('/today');
	await page.getByRole('row').filter({ hasText: 'Jun Park' }).getByRole('button', { name: /Reply/ }).click();
	await expect(page).toHaveURL(/\/today/);
	const panel = page.getByRole('dialog', { name: /Jun Park/ });
	await expect(panel.getByText('Can we check in early?')).toBeVisible();
	await panel.getByLabel('Your reply').fill('Yes, from 12:00.');
	await panel.getByRole('button', { name: /^Send reply/ }).click();
	await expect(panel.getByText('Yes, from 12:00.')).toBeVisible();
	await expect(page).toHaveURL(/\/today/);
});

test('calendar: the Groups tab lists held group rooms with the release date and a link to the group', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.route('**/api/calendar**', async (route) => {
		const res = await route.fetch();
		const body = await res.json();
		await route.fulfill({ json: { ...body, holds: [{ id: 'h1', name: 'Alpha Tours', from: date(), to: date(), rooms: 4, unlinked: 3, releaseOn: date() }] } });
	});
	await page.goto('/calendar');
	await page.getByRole('button', { name: /^Held groups/ }).click();
	const row = page.getByRole('row').filter({ hasText: 'Alpha Tours' });
	await expect(row).toContainText('4');
	await expect(row).toContainText('3 not yet assigned');
	await expect(row.getByRole('link', { name: /Open group/ })).toHaveAttribute('href', /^\/guests\/groups\?open=[\w-]+$/);
	await expect(page.getByRole('region', { name: 'Calendar' })).toHaveCount(0);
	await page.getByRole('button', { name: 'Board' }).click();
	await expect(page.getByRole('region', { name: 'Calendar' })).toBeVisible();
});

for (const path of ['/calendar', '/today']) {
	test(`phone offline on ${path}: the shell tells the person the changes are kept, and the screen stays`, async ({ page }) => {
		await loginAs(page, path === '/today' ? 'lan@hotel.com' : 'daniel@hotel.com');
		await page.setViewportSize({ width: 390, height: 844 });
		await page.goto(path);
		await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
		await page.context().setOffline(true);
		await expect(page.getByRole('status').filter({ hasText: 'No connection' })).toBeVisible();
		await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth)).toBe(false);
		await page.context().setOffline(false);
		await expect(page.getByRole('status').filter({ hasText: 'No connection' })).toHaveCount(0);
	});
}

test('manager: a shift the system closed is a clock fix, one tap uses the last task and nothing moves alone', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	const fix = { shiftId: 's1', name: 'Tuan Nguyen', startedAt: '2026-11-23T05:00:00Z', endedAt: '2026-11-23T13:00:00Z', suggestedEnd: '2026-11-23T11:40:00Z' };
	let list = [fix];
	await page.route('**/api/duty/fixes', (route) => route.fulfill({ json: list }));
	let posted = '';
	await page.route('**/api/duty/shifts/s1/correct', (route) => { posted = route.request().postData() ?? ''; list = []; return route.fulfill({ json: { ok: true } }); });
	await page.goto('/today');
	const block = page.getByRole('region', { name: 'Clock fixes (1)' });
	await expect(block.getByText('Tuan Nguyen did not clock out')).toBeVisible();
	expect(posted).toBe('');
	await block.getByRole('button', { name: /^Use / }).click();
	await expect(page.getByRole('region', { name: /Clock fixes/ })).toHaveCount(0);
	expect(JSON.parse(posted).endedAt).toBe('2026-11-23T11:40:00.000Z');
});
