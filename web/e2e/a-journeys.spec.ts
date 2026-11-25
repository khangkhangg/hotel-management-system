// Named a-journeys so it runs first: the check-in journeys need Deluxe rooms free tonight, and later specs use them up.
import { expect, test } from '@playwright/test';
import { countActs, expectWithin, resetActs } from './budget';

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

test('F3 and F4: a guest with no room and a balance is roomed, paid and checked in in 2 actions', async ({ page }) => {
	await countActs(page);
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.goto('/arrivals');
	await bookWalkIn(page, 'Chain Guest');
	await resetActs(page);
	const open = page.getByRole('row', { name: /Chain Guest/ }).getByRole('button', { name: 'Assign room' });
	await open.scrollIntoViewIfNeeded();
	await open.click();
	await page.getByRole('dialog', { name: /Chain Guest/ }).getByRole('button', { name: /^Assign .*take .* and check in$/ }).click();
	await expect(page.getByRole('dialog', { name: /Chain Guest/ }).getByText('Checked in', { exact: true })).toBeVisible();
	await expectWithin(page, 2, 'F3 and F4');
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
	await page.goto('/arrivals');
	await bookWalkIn(page, 'Phone Guest');
	await page.getByRole('row', { name: /Phone Guest/ }).getByRole('button', { name: 'Assign room' }).click();
	const panel = page.getByRole('dialog', { name: /Phone Guest/ });
	const button = panel.getByRole('button', { name: /^Assign .*take .* and check in$/ });
	await expect(button).toBeVisible();
	const box = await button.boundingBox();
	expect(box!.x, 'button starts inside the screen').toBeGreaterThanOrEqual(0);
	expect(box!.x + box!.width, 'button ends inside the screen').toBeLessThanOrEqual(390);
	const clipped = await button.evaluate((el) => el.scrollWidth > el.clientWidth);
	expect(clipped, 'the label is cut off').toBe(false);
	const scrolls = await panel.evaluate((el) => el.scrollWidth > el.clientWidth);
	expect(scrolls, 'the panel scrolls sideways').toBe(false);
});

test('F12: a cancel can be undone from the toast, in 4 actions from the arrivals row', async ({ page }) => {
	await countActs(page);
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.goto('/arrivals');
	await bookWalkIn(page, 'Undo Guest');
	await resetActs(page);
	const open = page.getByRole('row', { name: /Undo Guest/ }).getByRole('button', { name: 'Assign room' });
	await open.scrollIntoViewIfNeeded();
	await open.click();
	const panel = page.getByRole('dialog', { name: /Undo Guest/ });
	await panel.getByRole('button', { name: 'Cancel booking' }).click();
	await page.getByRole('button', { name: 'Cancel booking' }).last().click();
	await expect(panel.getByText('Cancelled', { exact: true })).toBeVisible();
	await page.getByRole('button', { name: 'Undo', exact: true }).click();
	await expect(panel.getByText('Confirmed', { exact: true })).toBeVisible();
	await expectWithin(page, 4, 'F12 cancel and undo');
	// End with a real cancel, so the room is free again for the next spec.
	await panel.getByRole('button', { name: 'Cancel booking' }).click();
	await page.getByRole('button', { name: 'Cancel booking' }).last().click();
	await expect(panel.getByText('Cancelled', { exact: true })).toBeVisible();
});
