import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { addRoom } from './auto-helpers';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

const panel = (page: Page) => page.getByRole('dialog').filter({ has: page.getByRole('button', { name: 'Notes', exact: true }) });

// A name no other run or spec has used, so an earlier failed run cannot leave a second row with it.
const walkIn = `Walk In Guest ${Date.now().toString(36)}`;

test('the calendar shows the rooms, the bookings and the ones that still need a room', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/calendar');
	await expect(page.getByRole('group', { name: 'Room 101' })).toBeVisible();
	await expect(page.getByRole('group', { name: 'Room 202' })).toBeVisible();
	const tray = page.getByRole('region', { name: 'Bookings without a room' });
	await expect(tray.getByRole('button', { name: /Ana Reyes/ })).toBeVisible();
	await expect(tray.getByRole('button', { name: /Ben Carter/ })).toBeVisible();
});

test('a front desk person books a room, assigns it, checks in, takes payment and checks out', async ({ page }) => {
	const mine = await addRoom(); // a room of its own: earlier specs hold the others
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/calendar');
	await page.getByRole('button', { name: 'New booking', exact: true }).click();
	const dialog = page.getByRole('dialog', { name: 'New booking' });
	await dialog.getByLabel('Guest name').fill(walkIn);
	await expect(dialog.getByText('Available.')).toBeVisible();
	await expect(dialog.getByText(/1 night, ₫12,000/)).toBeVisible();
	await dialog.getByRole('button', { name: 'Create booking' }).click();

	const p = panel(page);
	await expect(p.getByRole('heading', { name: walkIn })).toBeVisible();
	const select = p.getByLabel('Room', { exact: true });
	await select.selectOption((await select.locator('option', { hasText: mine }).getAttribute('value'))!);
	// Wait for the server to take the room, then for the panel to show it, instead of guessing how long it takes under load.
	const assigned = page.waitForResponse((r) => /\/assign$/.test(r.url()) && r.request().method() === 'POST');
	await p.getByRole('button', { name: 'Assign room' }).click();
	const done = await assigned;
	expect(done.status(), await done.text()).toBe(204);
	await expect(p.getByText(/Room \d+/).first()).toBeVisible({ timeout: 15_000 });
	// The guest settles at check-out, so check in without taking the balance.
	await p.getByRole('group', { name: 'Take payment at check-in' }).getByRole('button', { name: 'Pay later' }).click();
	await p.getByRole('button', { name: 'Check in' }).click();
	await expect(p.getByText('Checked in', { exact: true }).first()).toBeVisible();

	await p.getByRole('button', { name: 'Money', exact: true }).click();
	await expect(p.getByRole('row', { name: /Balance due/ })).toContainText('₫12,000');
	await p.getByLabel('Amount').fill('12000');
	await p.getByRole('button', { name: 'Take payment' }).click();
	await expect(p.getByRole('row', { name: /Balance due/ })).toContainText('₫0');

	await p.getByRole('button', { name: 'Check out' }).click();
	await expect(page.getByText('Checked out. The room is marked dirty.')).toBeVisible();
	await p.getByRole('button', { name: 'Notes', exact: true }).click();
	await expect(p.getByText('checked the guest out')).toBeVisible();
});

test('a booking cannot be made on a full night, and the form says so before saving', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/calendar');
	// A night of its own, far from tonight: the other specs book tonight's rooms, so the two suites are only sure to be free here.
	// The hotel keeps Ho Chi Minh time (UTC+7). The night is random so a second run on the same server still finds it free.
	const day = (n: number) => new Date(Date.now() + 7 * 3600e3 + n * 86400e3).toISOString().slice(0, 10);
	const first = 30 + Math.floor(Math.random() * 120);
	const dialog = page.getByRole('dialog', { name: 'New booking' });
	const openSuite = async () => {
		await page.getByRole('button', { name: 'New booking', exact: true }).click();
		await dialog.getByRole('group', { name: 'Room type' }).getByRole('button', { name: 'Suite' }).click();
		await dialog.getByLabel('Arrival', { exact: true }).fill(day(first));
		await dialog.getByLabel('Departure', { exact: true }).fill(day(first + 1));
	};
	await openSuite();
	await dialog.getByLabel('Guest name').fill('Suite Seeker');
	await expect(dialog.getByText('Available.')).toBeVisible();
	// Two suites exist: take both, and the third is refused.
	for (const name of ['One', 'Two']) {
		await dialog.getByLabel('Guest name').fill(name);
		await dialog.getByRole('button', { name: 'Create booking' }).click();
		await page.getByRole('dialog').filter({ has: page.getByRole('button', { name: 'Notes', exact: true }) }).getByRole('button', { name: 'Close' }).click();
		await openSuite();
	}
	await dialog.getByLabel('Guest name').fill('Three');
	await expect(dialog.getByText('No room is left on one of those nights.')).toBeVisible();
	await expect(dialog.getByRole('button', { name: 'Create booking' })).toBeDisabled();
});

test('a note tags a colleague, whose bell count rises, and the thread shows it live', async ({ page, browser }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/calendar');
	await page.getByRole('region', { name: 'Bookings without a room' }).getByRole('button', { name: /Ben Carter/ }).click();
	const p = panel(page);
	await expect(p.getByRole('heading', { name: /Ben Carter/ })).toBeVisible();

	// The colleague has the same booking open in another browser.
	const other = await browser.newContext();
	const second = await other.newPage();
	await loginAs(second, 'mai@hotel.com');
	await second.goto('/calendar');
	await second.getByRole('region', { name: 'Bookings without a room' }).getByRole('button', { name: /Ben Carter/ }).click();
	await expect(panel(second).getByRole('heading', { name: /Ben Carter/ })).toBeVisible();

	await p.getByRole('button', { name: 'Notes', exact: true }).click();
	await p.getByLabel('Write a note').fill('Please check the deposit @Mai');
	await p.getByRole('option', { name: /Mai Pham/ }).click();
	await p.getByRole('button', { name: 'Add note' }).click();
	await expect(p.getByText(/Please check the deposit @Mai Pham/)).toBeVisible();

	// Without a reload, the second browser sees the note and the bell count.
	await panel(second).getByRole('button', { name: 'Notes', exact: true }).click();
	await expect(panel(second).getByText(/Please check the deposit/)).toBeVisible({ timeout: 4000 });
	await expect(second.getByRole('button', { name: /Notifications, \d+ unread/ })).toBeVisible({ timeout: 4000 });
	await panel(second).getByRole('button', { name: 'Mark done' }).click();
	await expect(panel(second).getByText(/@Mai Pham ✓/)).toBeVisible();
	await other.close();
});

test('the calendar and the booking panel pass axe and fit at every width', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	for (const width of [390, 744, 1280]) {
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/calendar');
		// Below 1024px the calendar is a day list, so the room groups of the board are only there from 1024px up.
		if (width >= 1024) await expect(page.getByRole('group', { name: 'Room 101' })).toBeVisible();
		else await expect(page.getByRole('region', { name: 'Bookings without a room' })).toBeVisible();
		await page.waitForTimeout(700);
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth), `scrolls sideways at ${width}`).toBe(true);
		let result = await new AxeBuilder({ page }).analyze();
		expect(result.violations.map((v) => `${v.id}: ${v.nodes[0]?.html}`), `calendar at ${width}`).toEqual([]);
		await page.getByRole('region', { name: 'Bookings without a room' }).getByRole('button', { name: /Ana Reyes/ }).click();
		await expect(panel(page).getByRole('heading', { name: /Ana Reyes/ })).toBeVisible();
		await page.waitForTimeout(700);
		result = await new AxeBuilder({ page }).analyze();
		expect(result.violations.map((v) => `${v.id}: ${v.nodes[0]?.html}`), `panel at ${width}`).toEqual([]);
	}
});
