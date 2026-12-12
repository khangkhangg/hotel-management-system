// Named a-journeys so it runs first: the check-in journeys need Deluxe rooms free tonight, and later specs use them up.
import { expect, test } from '@playwright/test';
import { countActs, expectWithin, resetActs } from './budget';
import { addRoom } from './auto-helpers';


test('F6: a phone call about a booking opens the stay in 2 actions', async ({ page }) => {
	await countActs(page);
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.goto('/calendar');
	await expect(page.getByRole('searchbox', { name: 'Search guest, code or phone' })).toBeVisible();
	await resetActs(page);
	await page.keyboard.press('/');
	await page.keyboard.type('ben carter');
	await expect(page.getByRole('button', { name: /Ben Carter [A-Z0-9]{8} · / })).toBeVisible();
	await page.keyboard.press('Enter');
	await expect(page.getByRole('dialog', { name: 'Ben Carter' })).toBeVisible();
	await expectWithin(page, 2, 'F6');
});

test('F6: a guest found by phone digits opens the same way', async ({ page }) => {
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.goto('/calendar');
	await page.getByRole('searchbox', { name: 'Search guest, code or phone' }).fill('90 000');
	await expect(page.getByRole('button', { name: /Ben Carter [A-Z0-9]{8} · / })).toBeVisible();
});

async function bookWalkIn(page: import('@playwright/test').Page, name: string) {
	await page.getByRole('button', { name: 'New booking', exact: true }).click();
	const dialog = page.getByRole('dialog', { name: 'New booking' });
	await dialog.getByLabel('Guest name').fill(name);
	await expect(dialog.getByText('Available.')).toBeVisible();
	await dialog.getByRole('button', { name: 'Create booking' }).click();
	await expect(page.getByRole('dialog', { name: new RegExp(name) })).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(page.getByRole('dialog')).toHaveCount(0);
}

test('F3 and F4: a guest with no room and a balance is roomed, paid and checked in in 3 actions', async ({ page }) => {
	await countActs(page);
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.goto('/today');
	await bookWalkIn(page, 'Chain Guest');
	await resetActs(page);
	const open = page.getByRole('row', { name: /Chain Guest/ }).getByRole('button', { name: 'Assign room' });
	await open.scrollIntoViewIfNeeded();
	await open.click();
	await page.getByRole('dialog', { name: /Chain Guest/ }).getByRole('combobox', { name: 'Room' }).selectOption({ index: 1 });
	const chain = page.getByRole('dialog', { name: /Chain Guest/ });
	await chain.getByRole('button', { name: 'Assign room' }).click();
	await chain.getByRole('button', { name: /^Take .* and check in$/ }).click();
	await expect(page.getByRole('dialog', { name: /Chain Guest/ }).getByText('Checked in', { exact: true })).toBeVisible();
	await expectWithin(page, 3, 'F3 and F4');
	await expect(page.getByRole('dialog', { name: /Chain Guest/ }).getByText('Paid in full')).toBeVisible();
	// The confirmation toast must not sit on top of the next step's button.
	const toast = await page.getByText('Checked in.').boundingBox();
	const next = await page.getByRole('dialog', { name: /Chain Guest/ }).getByRole('button', { name: 'Check out' }).boundingBox();
	const overlaps = !!toast && !!next && toast.x < next.x + next.width && toast.x + toast.width > next.x && toast.y < next.y + next.height && toast.y + toast.height > next.y;
	expect(overlaps, 'the toast covers the Check out button').toBe(false);
});

test('F3 and F4 on a phone: the chained button fits the screen and shows all of its words', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.goto('/today');
	const mine = await addRoom(); // a room of its own: earlier specs hold the others
	await bookWalkIn(page, 'Phone Guest');
	await page.getByRole('row', { name: /Phone Guest/ }).getByRole('button', { name: 'Assign room' }).click();
	const panel = page.getByRole('dialog', { name: /Phone Guest/ });
	const rooms = panel.getByRole('combobox', { name: 'Room' });
	await rooms.selectOption((await rooms.locator('option', { hasText: mine }).getAttribute('value'))!);
	await panel.getByRole('button', { name: 'Assign room' }).click();
	const button = panel.getByRole('button', { name: /^Take .* and check in$/ });
	await expect(button).toBeVisible();
	const box = await button.boundingBox();
	expect(box!.x, 'button starts inside the screen').toBeGreaterThanOrEqual(0);
	expect(box!.x + box!.width, 'button ends inside the screen').toBeLessThanOrEqual(390);
	const clipped = await button.evaluate((el) => el.scrollWidth > el.clientWidth);
	expect(clipped, 'the label is cut off').toBe(false);
	const scrolls = await panel.evaluate((el) => el.scrollWidth > el.clientWidth);
	expect(scrolls, 'the panel scrolls sideways').toBe(false);
	// Design system, Screen sizes: 44px controls on a phone, and a footer that is one row, not two.
	for (const name of ['Booking', 'Money', 'Notes']) {
		const tab = await panel.getByRole('button', { name: new RegExp('^' + name) }).boundingBox();
		expect(tab!.height, name + ' tab height').toBeGreaterThanOrEqual(44);
	}
	const foot = await panel.locator('footer').boundingBox();
	expect(foot!.height, 'footer height').toBeLessThanOrEqual(80);
	await expect(panel.getByRole('group', { name: 'Take payment at check-in' }).getByRole('button', { name: 'Pay later' })).toBeVisible();
	// Design system, Always 13: a label must not be cut or run into its neighbour. Each choice holds its own words.
	const cut = await panel.getByRole('group', { name: 'Take payment at check-in' }).getByRole('button').evaluateAll((els) => els.filter((e) => e.scrollWidth > e.clientWidth).map((e) => e.textContent));
	expect(cut, 'choices whose words do not fit').toEqual([]);
});

test('F12: a cancel can be undone from the toast, in 5 actions from the arrivals row (open, More, Cancel, confirm, Undo)', async ({ page }) => {
	await countActs(page);
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.goto('/today');
	await bookWalkIn(page, 'Undo Guest');
	await resetActs(page);
	const open = page.getByRole('row', { name: /Undo Guest/ }).getByRole('button', { name: 'Assign room' });
	await open.scrollIntoViewIfNeeded();
	await open.click();
	const panel = page.getByRole('dialog', { name: /Undo Guest/ });
	await panel.getByRole('button', { name: 'More actions' }).click();
	await panel.getByRole('menuitem', { name: 'Cancel booking' }).click();
	await page.getByRole('button', { name: 'Cancel booking' }).last().click();
	await expect(panel.getByText('Cancelled', { exact: true })).toBeVisible();
	// Design system, Toast: the result shows where the eye already is, inside the panel and above its footer.
	const toast = await page.getByText('Booking cancelled and the room is back on sale.').boundingBox();
	const frame = await panel.boundingBox();
	const foot = await panel.locator('footer').boundingBox();
	expect(toast!.x, 'toast starts inside the panel, toast ' + JSON.stringify(toast) + ' frame ' + JSON.stringify(frame)).toBeGreaterThanOrEqual(frame!.x);
	expect(toast!.x + toast!.width, 'toast ends inside the panel').toBeLessThanOrEqual(frame!.x + frame!.width);
	if (foot) expect(toast!.y + toast!.height, 'toast sits above the footer').toBeLessThanOrEqual(foot.y); // a cancelled stay has no footer
	await page.getByRole('button', { name: 'Undo', exact: true }).click();
	await expect(panel.getByText('Confirmed', { exact: true })).toBeVisible();
	await expectWithin(page, 5, 'F12 cancel and undo');
	// End with a real cancel, so the room is free again for the next spec.
	await panel.getByRole('button', { name: 'More actions' }).click();
	await panel.getByRole('menuitem', { name: 'Cancel booking' }).click();
	await page.getByRole('button', { name: 'Cancel booking' }).last().click();
	await expect(panel.getByText('Cancelled', { exact: true })).toBeVisible();
});

async function cancelFor(page: import('@playwright/test').Page, name: RegExp) {
	const panel = page.getByRole('dialog', { name });
	await panel.getByRole('button', { name: 'More actions' }).click();
	await panel.getByRole('menuitem', { name: 'Cancel booking' }).click();
	await page.getByRole('button', { name: 'Cancel booking' }).last().click();
	await expect(panel.getByText('Cancelled', { exact: true })).toBeVisible();
}

test('F7: new dates from the panel can be undone from the toast, in 4 actions', async ({ page }) => {
	await countActs(page);
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.goto('/today');
	await bookWalkIn(page, 'Stretch Guest');
	await resetActs(page);
	const open = page.getByRole('row', { name: /Stretch Guest/ }).getByRole('button', { name: 'Assign room' });
	await open.scrollIntoViewIfNeeded();
	await open.click();
	const panel = page.getByRole('dialog', { name: /Stretch Guest/ });
	await expect(panel.getByText('(1 night)')).toBeVisible();
	await panel.getByText('Change dates or room').click();
	// The sample hotel keeps Ho Chi Minh time (UTC+7), so two days on is counted in that zone.
	await panel.getByLabel('Departure').fill(new Date(Date.now() + 7 * 3600e3 + 2 * 86400e3).toISOString().slice(0, 10));
	await panel.getByRole('button', { name: 'Save changes' }).click();
	await expect(panel.getByText('(2 nights)')).toBeVisible();
	await page.getByRole('button', { name: 'Undo', exact: true }).click();
	await expect(panel.getByText('(1 night)')).toBeVisible();
	await expectWithin(page, 4, 'F7 change and undo');
	await cancelFor(page, /Stretch Guest/);
});

test('F11b: a refund that waits for a manager can be withdrawn from the toast', async ({ page }) => {
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.goto('/today');
	await bookWalkIn(page, 'Refund Guest');
	await page.getByRole('row', { name: /Refund Guest/ }).getByRole('button', { name: 'Assign room' }).click();
	const panel = page.getByRole('dialog', { name: /Refund Guest/ });
	await panel.getByRole('button', { name: /^Money/ }).click();
	await panel.getByRole('button', { name: 'Take payment' }).click();
	await expect(panel.getByRole('row', { name: /Balance due/ })).toContainText('₫0');
	await panel.getByText('Refund', { exact: true }).click();
	await panel.getByLabel('Reason for the refund').fill('guest unhappy');
	await panel.getByRole('button', { name: /^Refund the rest of/ }).click();
	await panel.getByRole('button', { name: 'Confirm refund' }).click();
	await expect(page.getByText('waits for a manager')).toBeVisible();
	await page.getByRole('button', { name: 'Undo', exact: true }).click();
	await expect(page.getByText('Refund request withdrawn.')).toBeVisible();
	await panel.getByRole('button', { name: /^Booking/ }).click();
	await cancelFor(page, /Refund Guest/);
});

test('on a tablet the header search is an icon that opens the box, and the slash key opens it too', async ({ page }) => {
	await page.setViewportSize({ width: 744, height: 900 });
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.goto('/today');
	const icon = page.getByRole('button', { name: 'Search', exact: true });
	await expect(icon).toBeVisible();
	await expect(page.getByRole('searchbox')).toBeHidden();
	await icon.click();
	await expect(page.getByRole('searchbox', { name: 'Search guest, code or phone' })).toBeFocused();
	await page.keyboard.type('ana');
	await expect(page.getByRole('button', { name: /Ana Reyes/ }).first()).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(page.getByRole('searchbox')).toBeHidden();
	await page.keyboard.press('/');
	await expect(page.getByRole('searchbox')).toBeFocused();
});

test('M3: a manager gives a room to a housekeeper, who then sees it first as theirs', async ({ page }) => {
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.goto('/today');
	await bookWalkIn(page, 'Room Guest');
	const open = page.getByRole('row', { name: /Room Guest/ }).getByRole('button', { name: 'Assign room' });
	await open.scrollIntoViewIfNeeded();
	await open.click();
	const panel = page.getByRole('dialog', { name: /Room Guest/ });
	await panel.getByRole('group', { name: 'Take payment at check-in' }).getByRole('button', { name: 'Pay later' }).click();
	await panel.getByRole('combobox', { name: 'Room' }).selectOption({ index: 1 });
	await panel.getByRole('button', { name: 'Assign room' }).click();
	await panel.getByRole('button', { name: /^(Take .* and check in|Check in)$/ }).click();
	await panel.getByRole('button', { name: 'Check out' }).click();
	await page.getByRole('button', { name: 'Check out anyway' }).click(); // the balance is still owed, so the desk confirms
	await expect(page.getByText(/Checked out/).first()).toBeVisible();

	await page.request.get('/api/test/login?email=mai@hotel.com');
	await page.goto('/rooms');
	const row = page.getByRole('region', { name: 'Cleaning today' }).getByRole('row').nth(1);
	await row.getByLabel('Assigned to').selectOption({ label: 'Tuan Le' });
	await expect(page.getByText('Room given.').first()).toBeVisible();

	await page.request.get('/api/test/login?email=tuan@hotel.com');
	await page.goto('/rooms');
	const first = page.getByRole('region', { name: 'Yours' }).getByRole('row').nth(1);
	await expect(first.getByText('Yours')).toBeVisible();
	// The housekeeper does the job, so the room is clean again for the specs that follow.
	const number = (await first.innerText()).match(/\d{3}/)![0];
	await first.getByRole('button', { name: 'Start' }).click();
	await first.getByRole('button', { name: 'Mark clean' }).click();
	await expect(page.getByRole('list', { name: /^Done today/ })).toContainText(number);
});

test('F5: a walk-in is booked, roomed and checked in in 2 actions plus typing', async ({ page }) => {
	await countActs(page);
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.goto('/today');
	await expect(page.getByRole('button', { name: 'New booking', exact: true })).toBeVisible();
	await resetActs(page);
	await page.getByRole('button', { name: 'New booking', exact: true }).click();
	const dialog = page.getByRole('dialog', { name: 'New booking' });
	await dialog.getByLabel('Guest name').fill('Desk Walkin');
	await expect(dialog.getByText('Available.')).toBeVisible();
	await dialog.getByRole('button', { name: 'Book and check in' }).click();
	const panel = page.getByRole('dialog', { name: /Desk Walkin/ });
	await expect(panel.getByText('Checked in', { exact: true })).toBeVisible();
	await expectWithin(page, 2, 'F5 walk-in');
	await expect(panel.getByText(/Room \d+/)).toBeVisible();
});
