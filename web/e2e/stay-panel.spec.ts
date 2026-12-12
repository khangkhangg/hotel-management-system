import { expect, test, type Page } from '@playwright/test';
import { countActs, expectWithin, resetActs } from './budget';
import { expectCleanScreen, stayFromToday } from './journey-checks';
import { addRoom } from './auto-helpers';

// Wave 2 task 2: the Stay panel and the New booking page (docs/specs/wave2/stay.md).
// Rooms: each test uses its own room index so the tests do not collide with the other specs.

async function openFromToday(page: Page, guest: RegExp) {
	await page.goto('/today');
	const row = page.getByRole('row', { name: guest });
	await row.getByRole('button', { name: /^(Assign room|Take payment|Check in)$/ }).first().click();
	return page.getByRole('dialog');
}

test('Stay: the booking tab names the next step', async ({ page }) => {
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await stayFromToday(page, 'Stay Steps One', 1);
	const panel = await openFromToday(page, /Stay Steps One/);
	await expect(panel.getByRole('button', { name: 'Choose a room' })).toBeVisible();
	await expect(panel.getByText('Assign a room before checking in.')).toHaveCount(0);
	await expectCleanScreen(page, 'Stay steps');
});

test('Stay: a failed money step leaves the room assigned, says so and is not tried again', async ({ page }) => {
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await stayFromToday(page, 'Stay Steps Two', 1, { roomIndex: 4 });
	let posts = 0;
	await page.route(/\/api\/reservations\/[^/]+\/take-payment-and-check-in$/, (route) => {
		posts++;
		return route.fulfill({ status: 409, contentType: 'application/json', body: JSON.stringify({ error: { code: 'payment_failed', message: 'The day is closed. A manager can reopen it.' } }) });
	});
	const panel = await openFromToday(page, /Stay Steps Two/);
	await panel.getByRole('button', { name: /^Take .* and check in$/ }).click();
	await expect(panel.getByText('The day is closed. A manager can reopen it.')).toBeVisible();
	await expect(panel.getByText('Room assigned. Money not taken. Next step: take payment.')).toBeVisible();
	await expect(panel.getByRole('button', { name: /^Take .* and check in$/ })).toBeVisible();
	await page.waitForTimeout(1500);
	expect(posts, 'one request, no hidden retry').toBe(1);
});

test('Stay: a booking that does not load says so and offers Try again and Close', async ({ page }) => {
	await page.request.get('/api/test/login?email=lan@hotel.com');
	const id = await stayFromToday(page, 'Stay Load Error', 1);
	let fail = true;
	await page.route(new RegExp(`/api/reservations/${id}$`), (route) => (fail ? route.abort() : route.continue()));
	const panel = await openFromToday(page, /Stay Load Error/);
	await expect(panel.getByText('This booking did not load.')).toBeVisible();
	await expect(panel.getByRole('button', { name: 'Close' }).first()).toBeVisible();
	fail = false;
	await panel.getByRole('button', { name: 'Try again' }).click();
	await expect(panel.getByText('Stay Load Error').first()).toBeVisible();
});

for (const [name, size] of [['1280', { width: 1280, height: 800 }], ['390', { width: 390, height: 844 }]] as const) {
	test(`New booking page at ${name}: one form, name and create`, async ({ browser, baseURL }) => {
		// '/bookings/new' needs a menu entry in nav.ts (the shell agent owns it); until then every role is sent away.
		await addRoom(); // the nights may be full by now
		const ctx = await browser.newContext({ baseURL, viewport: size });
		const page = await ctx.newPage();
		try {
			await page.request.get('/api/test/login?email=lan@hotel.com');
			await countActs(page);
			await page.goto('/bookings/new');
			await resetActs(page);
			const dialog = page.getByRole('dialog', { name: 'New booking' });
			await expect(dialog).toBeVisible();
			await dialog.getByLabel('Guest name').fill(`Page Guest ${name}`);
			await expect(dialog.getByText('Available.')).toBeVisible();
			await dialog.getByRole('button', { name: 'Create booking' }).click();
			await expect(page).toHaveURL(/\/calendar$/);
			await expectWithin(page, 3, 'F5');
			await expectCleanScreen(page, `New booking ${name}`);
		} finally {
			await ctx.close();
		}
	});
}
