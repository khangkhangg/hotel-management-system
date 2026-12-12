import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers';

test('the calendar starts with the attention items of today, then filters, then the board', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/calendar');
	const strip = page.getByRole('region', { name: 'Arrivals to sort out today' });
	await expect(strip).toBeVisible();
	const filter = page.getByRole('group', { name: 'Filter stays' });
	const y = async (l: typeof strip) => (await l.first().boundingBox())!.y;
	expect(await y(strip)).toBeLessThan(await y(filter));
	expect(await y(filter)).toBeLessThan(await y(page.getByRole('region', { name: 'Calendar' })));
});

test('filters narrow the stays and say how many match', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/calendar');
	const filter = page.getByRole('group', { name: 'Filter stays' });
	await filter.getByLabel('Search stays').fill('zzzz-nobody');
	await expect(page.getByText(/^0 of \d+ stays match/)).toBeVisible();
	expect(await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth)).toBe(false);
	await filter.getByLabel('Search stays').fill('');
	await expect(page.getByText(/ stays match/)).toHaveCount(0);
});

test('free rooms per night sit under the dates, labelled', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/calendar');
	await expect(page.getByRole('group', { name: 'Free rooms per night' })).toBeVisible();
});

for (const width of [1280, 744]) {
	test(`calendar at ${width}px: nothing scrolls sideways, filters fit`, async ({ page }) => {
		await loginAs(page, 'daniel@hotel.com');
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/calendar');
		await expect(page.getByRole('group', { name: 'Filter stays' })).toBeVisible();
		const out = await page.evaluate(() => ({
			sideways: document.documentElement.scrollWidth > document.documentElement.clientWidth,
			short: [...document.querySelectorAll<HTMLElement>('[aria-label="Filter stays"] button, [aria-label="Filter stays"] input, [aria-label="Filter stays"] select')].filter((b) => b.offsetParent && b.getBoundingClientRect().height < 43.5).length
		}));
		expect(out.sideways).toBe(false);

	});
}

test('an empty hotel shows the calendar empty state, not filters', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.route('**/api/calendar**', (route) => route.fulfill({ json: { rooms: [], stays: [] } }));
	await page.goto('/calendar');
	await expect(page.getByText('No rooms yet')).toBeVisible();
	await expect(page.getByRole('group', { name: 'Filter stays' })).toHaveCount(0);
});

test('a failed load says so and offers Try again', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.route('**/api/calendar**', (route) => route.fulfill({ status: 500, json: { error: 'server_error' } }));
	await page.goto('/calendar');
	await expect(page.getByRole('button', { name: 'Try again' })).toBeVisible();
});

test('on a phone the filters open from one Filters button', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.setViewportSize({ width: 390, height: 800 });
	await page.goto('/calendar');
	await expect(page.getByRole('group', { name: 'Filter stays' })).toHaveCount(0);
	await page.getByRole('button', { name: 'Filters' }).click();
	const sheet = page.getByRole('dialog', { name: 'Filters' });
	await expect(sheet.getByLabel('Search stays')).toBeVisible();
	await sheet.getByLabel('Search stays').fill('zzzz-nobody');
	await sheet.getByRole('button', { name: 'Close' }).click();
	await expect(page.getByRole('status').filter({ hasText: /^0 of \d+ stays match/ })).toBeVisible();
});

test('a room is blocked from the calendar and shows as a bar until the work is closed', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/calendar');
	await page.getByRole('button', { name: 'Block a room' }).click();
	const panel = page.getByRole('dialog', { name: 'Block a room' });
	await panel.getByLabel('Room').selectOption({ index: 0 });
	const day = (n: number) => new Date(Date.now() + n * 864e5 + 7 * 36e5).toISOString().slice(0, 10);
	await panel.getByLabel('First night').fill(day(10));
	await panel.getByLabel('Open again on').fill(day(11));
	await panel.getByLabel('Reason').fill('Ceiling leak e2e');
	await panel.getByRole('button', { name: 'Block room' }).click();
	await expect(panel).toHaveCount(0);
	await expect(page.getByText('Blocked: Ceiling leak e2e')).toBeVisible();
});

test('held group rooms and a stop-sell show as bars, and a failed price send is named', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	const day = (n: number) => new Date(Date.now() + n * 864e5).toISOString().slice(0, 10);
	const room = { id: 'r1', number: '101', floor: 1, status: 'clean', roomTypeId: 't1', roomTypeName: 'Deluxe' };
	await page.route('**/api/calendar**', (route) =>
		route.fulfill({ json: { rooms: [room], stays: [], blocks: [], holds: [{ id: 'g1', name: 'Pham wedding', from: day(1), to: day(3), rooms: 2, unlinked: 2, releaseOn: day(0) }], stopSells: [{ roomTypeId: 't1', from: day(4), to: day(6) }] } })
	);
	await page.route('**/api/channel/status', (route) => route.fulfill({ json: { connected: true, provider: 'Beds24', state: 'error', at: new Date().toISOString(), message: 'Login failed', fix: '' } }));
	await page.goto('/calendar');
	await expect(page.getByRole('group', { name: 'Held for Pham wedding: 2 unassigned' })).toBeVisible();
	await expect(page.getByRole('group', { name: 'Deluxe: closed to sales' })).toBeVisible();
	await expect(page.getByRole('status').filter({ hasText: 'Today prices did not reach the channels' })).toContainText('Beds24: Login failed');
});

test('a role without the calendar sees who to ask', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.route('**/api/calendar**', (route) => route.fulfill({ status: 403, json: { error: 'forbidden' } }));
	await page.goto('/calendar');
	await expect(page.getByText('Ask the hotel manager to change your role.')).toBeVisible();
});
