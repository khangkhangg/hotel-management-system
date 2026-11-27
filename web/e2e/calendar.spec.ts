import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

const nights = (from: string, to: string) => (Date.parse(to) - Date.parse(from)) / 86400000;

// Columns are days from today. The drags use columns 2 to 6 so every cell is inside the window.
async function cell(page: Page, room: string, column: number) {
	const row = page.getByRole('group', { name: `Room ${room}` });
	await row.scrollIntoViewIfNeeded();
	const box = await row.locator('.cell').nth(column).boundingBox();
	return { x: box!.x + box!.width / 2, y: box!.y + box!.height / 2, w: box!.width };
}

async function dragBook(page: Page, room: string, a: number, b: number) {
	const from = await cell(page, room, a);
	const to = await cell(page, room, b);
	await page.mouse.move(from.x, from.y);
	await page.mouse.down();
	await page.mouse.move(to.x, to.y, { steps: 6 });
	await page.mouse.up();
}

test('dragging across free nights opens New booking for those nights and that room', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/calendar');
	await dragBook(page, '101', 2, 3);
	const dialog = page.getByRole('dialog', { name: 'New booking' });
	await expect(dialog).toBeVisible();
	const arrival = await dialog.getByLabel('Arrival').inputValue();
	const departure = await dialog.getByLabel('Departure').inputValue();
	expect(nights(arrival, departure)).toBe(2);
	await expect(dialog.getByText(/Goes into room 101/)).toBeVisible();
});

test('a booking dragged onto a room lands in it, then its ends and body change the dates and the room', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/calendar');
	await dragBook(page, '102', 4, 5);
	const dialog = page.getByRole('dialog', { name: 'New booking' });
	await dialog.getByLabel('Guest name').fill('Drag Guest');
	await expect(dialog.getByText('Available.')).toBeVisible();
	await dialog.getByRole('button', { name: 'Create booking' }).click();
	await expect(page.getByRole('dialog', { name: /Drag Guest/ })).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(page.getByRole('dialog')).toHaveCount(0);
	const row = page.getByRole('group', { name: 'Room 102' });
	const bar = row.getByRole('button', { name: /Drag Guest/ });
	await expect(bar).toBeVisible();
	const one = (await cell(page, '102', 4)).w;
	const width = async () => (await bar.boundingBox())!.width;
	const before = await width();

	// Drag the last night's edge one day later: three nights, and the toast says what the price became.
	const box = (await bar.boundingBox())!;
	await page.mouse.move(box.x + box.width - 3, box.y + box.height / 2);
	await page.mouse.down();
	await page.mouse.move(box.x + box.width - 3 + one, box.y + box.height / 2, { steps: 6 });
	await page.mouse.up();
	await expect(page.getByText(/Drag Guest: .* Total ₫36,000, was ₫24,000\./)).toBeVisible();
	await expect.poll(width).toBeGreaterThan(before + one / 2);

	// Move it to room 103 by dragging the body down one row: the same nights, another room.
	const target = await cell(page, '103', 6);
	await bar.scrollIntoViewIfNeeded();
	const moved = (await bar.boundingBox())!;
	await page.mouse.move(moved.x + moved.width / 2, moved.y + moved.height / 2);
	await page.mouse.down();
	await page.mouse.move(moved.x + moved.width / 2, target.y, { steps: 6 });
	await page.mouse.up();
	await expect(page.getByRole('group', { name: 'Room 103' }).getByRole('button', { name: /Drag Guest/ })).toBeVisible();

	// The keyboard does the same without a pointer: Alt and an arrow key move the stay a day.
	const kb = page.getByRole('group', { name: 'Room 103' }).getByRole('button', { name: /Drag Guest/ });
	const x0 = (await kb.boundingBox())!.x;
	await kb.focus();
	await page.keyboard.press('Alt+ArrowRight');
	await expect.poll(async () => (await kb.boundingBox())!.x).toBeGreaterThan(x0 + one / 2);
});

test('a group books several rooms in one booking and sees the price of each', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/calendar');
	await page.getByRole('button', { name: 'New booking', exact: true }).click();
	const dialog = page.getByRole('dialog', { name: 'New booking' });
	await dialog.getByLabel('Guest name').fill('Group Guest');
	await dialog.getByRole('button', { name: 'Add another room' }).click();
	await expect(dialog.getByText(/Room 1: 1 night, ₫12,000/)).toBeVisible();
	await expect(dialog.getByText(/Room 2: 1 night, ₫12,000/)).toBeVisible();
	await expect(dialog.getByText(/Total ₫24,000/)).toBeVisible();
	await dialog.getByRole('button', { name: 'Remove room 2' }).click();
	await expect(dialog.getByText(/Room 2/)).toHaveCount(0);
});

test('the booking panel changes the departure without dragging, and says what it does to the price', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/calendar');
	await page.getByRole('button', { name: 'New booking', exact: true }).click();
	const dialog = page.getByRole('dialog', { name: 'New booking' });
	await dialog.getByLabel('Guest name').fill('Panel Guest');
	await expect(dialog.getByText('Available.')).toBeVisible();
	await dialog.getByRole('button', { name: 'Create booking' }).click();
	const panel = page.getByRole('dialog', { name: /Panel Guest/ });
	await expect(panel).toBeVisible();
	await panel.getByText('Change dates or room').click();
	const departure = panel.getByLabel('Departure');
	const next = new Date(Date.parse(await departure.inputValue()) + 86400000).toISOString().slice(0, 10);
	await departure.fill(next);
	await panel.getByRole('button', { name: 'Save changes' }).click();
	await expect(page.getByText(/Stay changed\. Total ₫24,000, was ₫12,000\./)).toBeVisible();
});

test('nights in the past cannot be booked by dragging, and the grid says why', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/calendar');
	await page.getByRole('button', { name: 'Earlier week' }).click();
	await expect(page.getByRole('group', { name: 'Room 101' })).toBeVisible();
	await dragBook(page, '101', 2, 3);
	await expect(page.getByText('Those nights are in the past.')).toBeVisible();
	await expect(page.getByRole('dialog')).toHaveCount(0);
});

test('a room added to a group can have its own dates', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/calendar');
	await page.getByRole('button', { name: 'New booking', exact: true }).click();
	const dialog = page.getByRole('dialog', { name: 'New booking' });
	await dialog.getByLabel('Guest name').fill('Group Dates');
	await dialog.getByRole('button', { name: 'Add another room' }).click();
	const departure = await dialog.getByLabel('Departure', { exact: true }).inputValue();
	const later = new Date(Date.parse(departure) + 86400000).toISOString().slice(0, 10);
	await dialog.getByLabel('Room 2 departure').fill(later);
	await expect(dialog.getByText(/Room 1: 1 night, ₫/)).toBeVisible();
	await expect(dialog.getByText(/Room 2: 2 nights, ₫/)).toBeVisible();
});
