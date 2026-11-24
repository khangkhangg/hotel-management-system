import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

const WAITING = '22222222-2222-4222-8222-222222222222';
const ANSWERED = '11111111-1111-4111-8111-111111111111';

// The guests are stubbed so the order and the wording do not depend on what other specs left in the database.
async function stub(page: Page, posts: string[]) {
	await page.route(/\/api\/messages$/, (r) =>
		r.fulfill({
			json: [
				{ reservationId: ANSWERED, code: 'AAA111', guest: 'Answered Guest', last: 'Yes, parking is next door.', lastSender: 'staff', lastAt: '2026-11-25T09:00:00Z', unread: 0 },
				{ reservationId: WAITING, code: 'BBB222', guest: 'Waiting Guest', last: 'Can we check in early?', lastSender: 'guest', lastAt: '2026-11-25T07:00:00Z', unread: 0 }
			]
		})
	);
	await page.route(new RegExp(`/api/reservations/${WAITING}/messages$`), (r) => {
		if (r.request().method() === 'POST') {
			posts.push(r.request().postData() ?? '');
			return r.fulfill({ status: 201, json: {} });
		}
		return r.fulfill({ json: [{ sender: 'guest', body: 'Can we check in early?', createdAt: '2026-11-25T07:00:00Z' }] });
	});
	await page.route(new RegExp(`/api/reservations/${WAITING}$`), (r) =>
		r.fulfill({
			json: { id: WAITING, code: 'BBB222', status: 'confirmed', total: 24000, currency: 'USD', source: 'direct', createdAt: '2026-11-20T00:00:00Z', guest: { id: 'g', name: 'Waiting Guest' }, rooms: [{ id: 'rr', roomTypeId: 't', roomTypeName: 'Deluxe', roomId: null, roomNumber: null, ratePlanId: 'p', from: '2026-11-25', to: '2026-11-27', adults: 2, children: 0, nights: [] }] }
		})
	);
}

test('a guest who is waiting for an answer comes first and says so; an answered one does not', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await stub(page, []);
	await page.goto('/messages');
	const rows = page.getByRole('list', { name: 'Messages' }).getByRole('listitem');
	await expect(rows.first()).toContainText('Waiting Guest');
	await expect(rows.first()).toContainText('Needs reply');
	await expect(rows.last()).toContainText('Answered Guest');
	await expect(rows.last()).not.toContainText('Needs reply');
});

test('the conversation opens beside the list with the booking, and Ctrl+Enter sends the reply', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	const posts: string[] = [];
	await stub(page, posts);
	await page.goto('/messages');
	await page.getByRole('button', { name: /Waiting Guest/ }).click();
	const panel = page.getByRole('dialog', { name: /Waiting Guest/ });
	await expect(panel.getByText('Can we check in early?')).toBeVisible();
	await expect(panel.getByText('Nov 25 to Nov 27')).toBeVisible();
	await expect(panel.getByRole('link', { name: 'Open booking' })).toHaveAttribute('href', `/calendar?reservation=${WAITING}`);
	// A link in the panel uses the app's link colour, not the browser's blue.
	const colour = await panel.getByRole('link', { name: 'Open booking' }).evaluate((el) => getComputedStyle(el).color);
	expect(colour).not.toBe('rgb(0, 0, 238)');
	const reply = panel.getByLabel('Reply');
	await reply.fill('Yes, from 10 am.');
	await reply.press('Control+Enter');
	await expect.poll(() => posts.length).toBe(1);
	expect(posts[0]).toContain('Yes, from 10 am.');
	await expect(reply).toHaveValue('');
});
