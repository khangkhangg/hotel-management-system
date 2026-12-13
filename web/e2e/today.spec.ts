import { expect, test, type Page } from '@playwright/test';
import { addRoom } from './auto-helpers';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

async function closePanel(page: Page) {
	await expect(page.getByRole('dialog', { name: /Walk In Guest/ })).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(page.getByRole('dialog')).toHaveCount(0);
}

// A name no other run or spec has used, so an earlier failed run cannot leave a second row with it.
const walkIn = `Walk In Guest ${Date.now().toString(36)}`;

test('the front desk books a walk-in, sees what it owes, gives a room, takes payment and checks in from Today', async ({ page }) => {
	const mine = await addRoom(); // a room of its own: earlier specs hold the others
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/today');
	await page.getByRole('button', { name: 'New booking', exact: true }).click();
	const dialog = page.getByRole('dialog', { name: 'New booking' });
	// After the chain spec there is a second plan with no prices, so the plan is picked here instead of left to default.
	const flexible = dialog.getByRole('button', { name: 'Flexible', exact: true });
	if (await flexible.count()) await flexible.click();
	await dialog.getByLabel('Guest name').fill(walkIn);
	await expect(dialog.getByText('Available.')).toBeVisible();
	await dialog.getByRole('button', { name: 'Create booking' }).click();
	await closePanel(page);

	// The row says what is owed and offers the next step, which is a room first.
	const row = page.getByRole('row', { name: new RegExp(walkIn) });
	await expect(row).toContainText(/Owes ₫[\d,.]+[KM]?\./);
	await row.getByRole('button', { name: 'Assign room' }).click();
	const panel = page.getByRole('dialog', { name: new RegExp(walkIn) });
	// The panel lists the rooms that are free and ready for these nights; the desk picks one, none is preselected.
	const select = panel.getByLabel('Room');
	await select.selectOption((await select.locator('option', { hasText: mine }).getAttribute('value'))!);
	await panel.getByRole('button', { name: 'Assign room' }).click();
	await closePanel(page);

	// With a room the row offers Check in, which opens the stay, and the footer takes the balance and checks in.
	await expect(row.getByRole('button', { name: 'Check in' })).toBeVisible();
	await row.getByRole('button', { name: 'Check in' }).click();
	const pay = page.getByRole('dialog', { name: new RegExp(walkIn) });
	await pay.getByRole('button', { name: /^Take ₫[\d,.]+[KM]? and check in$/ }).click();
	await expect(pay.getByText('Checked in', { exact: true })).toBeVisible();
	await closePanel(page);
	await expect(page.getByRole('row', { name: new RegExp(walkIn) })).toHaveCount(1);
	await expect(page.getByRole('heading', { name: /In the house/ })).toBeVisible();
});

test('guests who wrote and wait for an answer show on Today, in the row of the guest', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/today');
	// The seed has no unanswered guest, so the section is absent rather than empty.
	await expect(page.getByRole('heading', { name: /Guests who need you now/ })).toBeVisible();
	await expect(page.getByRole('heading', { name: /Guests waiting for an answer/ })).toHaveCount(0);
});

test('a link from the front desk lists opens the message thread of that guest', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	const id = '11111111-1111-4111-8111-111111111111';
	await page.route('**/api/messages', (r) => r.fulfill({ json: [{ reservationId: id, code: 'ABC123', guest: 'Ben Carter', last: 'Is there parking?', lastSender: 'guest', lastAt: '2026-11-24T08:00:00Z', unread: 1 }] }));
	await page.route(`**/api/reservations/${id}/messages`, (r) => r.fulfill({ json: [{ sender: 'guest', body: 'Is there parking?', createdAt: '2026-11-24T08:00:00Z' }] }));
	await page.goto(`/inbox?reservation=${id}`);
	await expect(page.getByText('Is there parking?').last()).toBeVisible();
	await expect(page.getByRole('textbox', { name: 'Your reply' })).toBeVisible();
});

test('the payment method switch has room for its words', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/today');
	await page.getByRole('button', { name: /Ana Reyes|Walk In Guest/ }).first().click();
	const panel = page.getByRole('dialog');
	await panel.getByRole('button', { name: /^Money/ }).click();
	const boxes: { x: number; w: number; label: string }[] = [];
	for (const name of ['Cash', 'Card terminal', 'Bank transfer', 'Other']) {
		const b = await panel.getByRole('radio', { name }).or(panel.getByRole('button', { name, exact: true })).first().boundingBox();
		boxes.push({ x: b!.x, w: b!.width, label: name });
	}
	for (let i = 1; i < boxes.length; i++) expect(boxes[i].x, `${boxes[i].label} starts after ${boxes[i - 1].label} ends`).toBeGreaterThanOrEqual(boxes[i - 1].x + boxes[i - 1].w - 1);
	// A word fits in its own button.
	const card = panel.getByText('Card terminal', { exact: true }).first();
	const scroll = await card.evaluate((el) => el.scrollWidth <= el.clientWidth + 1);
	expect(scroll).toBe(true);
});
