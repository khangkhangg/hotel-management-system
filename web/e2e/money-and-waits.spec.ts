import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

const ago = (minutes: number) => new Date(Date.now() - minutes * 60_000).toISOString();

test('an alert writes money the way every screen does', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	const reply = page.waitForResponse((r) => /\/api\/alerts$/.test(r.url()));
	await page.goto('/today');
	const alerts: { checkKind: string; reason: { text: string } }[] = await (await reply).json();
	const text = alerts.find((a) => a.checkKind === 'unpaid_arrival')?.reason.text ?? '';
	expect(text).toContain('$240.00 still to pay');
	expect(text).not.toContain('USD');
});

test('the message list says how long a guest has waited, and when an answered thread was last written', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.route(/\/api\/messages$/, (r) =>
		r.fulfill({
			json: [
				{ reservationId: 'aaa', code: 'AAA111', guest: 'Answered Guest', last: 'Yes, parking is next door.', lastSender: 'staff', lastAt: ago(300), unread: 0 },
				{ reservationId: 'bbb', code: 'BBB222', guest: 'Waiting Guest', last: 'Can we check in early?', lastSender: 'guest', lastAt: ago(40), unread: 0 }
			]
		})
	);
	await page.goto('/messages');
	const rows = page.getByRole('list', { name: 'Messages' }).getByRole('listitem');
	await expect(rows.first()).toContainText('Waiting 40 min');
	await expect(rows.last()).not.toContainText('Waiting');
	await expect(rows.last()).toContainText(/\d:\d\d/);
});
