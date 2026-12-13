import { expect, test } from '@playwright/test';

test('a waiting refund on a phone reads as one card: name and amount, then two equal buttons', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	expect((await page.request.get('/api/test/login?email=mai%40hotel.com')).status()).toBe(204);
	const refund = { id: 'f1', reservationId: 'r1', code: 'VHXN6E5Q', guestName: 'Pia Novak', amount: 900, reason: 'guest unhappy with the room', currency: 'USD' };
	await page.route(/\/api\/payments\?/, (r) => r.fulfill({ json: { payments: [], pendingRefunds: [refund], totals: {} } }));
	await page.goto('/today');
	const row = page.getByRole('row').filter({ hasText: 'Pia Novak' });
	const name = (await row.getByRole('button', { name: 'Pia Novak (VHXN6E5Q)' }).boundingBox())!;
	const amount = (await row.getByRole('cell', { name: '$9.00', exact: true }).boundingBox())!;
	const approve = (await row.getByRole('button', { name: /^Approve/ }).boundingBox())!;
	const reject = (await row.getByRole('button', { name: /^Reject/ }).boundingBox())!;
	const box = (await row.boundingBox())!;
	expect(Math.abs(amount.y + amount.height / 2 - (name.y + name.height / 2))).toBeLessThan(12);
	expect(amount.x).toBeGreaterThan(name.x + name.width);
	expect(Math.abs(approve.width - reject.width)).toBeLessThan(2);
	expect(approve.width + reject.width).toBeGreaterThan(box.width * 0.8);
	await page.screenshot({ path: 'test-results/refund-phone.png' });
});

test('every block of Today on a phone is one card, and a row button sits under its reason', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	expect((await page.request.get('/api/test/login?email=mai%40hotel.com')).status()).toBe(204);
	await page.goto('/today');
	const stuck = page.getByRole('region', { name: /^Stuck today/ });
	await expect(stuck.getByRole('button', { name: 'Assign room' }).first()).toBeVisible();
	for (const block of await page.locator('section.today-list').all()) expect(await block.evaluate((e) => getComputedStyle(e).borderTopWidth)).toBe('1px');
	const row = stuck.getByRole('row').filter({ hasText: 'Assign room' }).first();
	const button = (await row.getByRole('button', { name: 'Assign room' }).boundingBox())!;
	const reason = (await row.getByRole('cell').filter({ hasText: 'No room yet' }).boundingBox())!;
	expect(button.y).toBeGreaterThanOrEqual(reason.y + reason.height - 1);
	expect(button.width).toBeGreaterThan((await row.boundingBox())!.width * 0.9);
});
