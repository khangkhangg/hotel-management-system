import { expect, test } from '@playwright/test';
import { api, personPage } from './auto-helpers';
import { expectCleanScreen, stayFromToday } from './journey-checks';

// The test hotel bills in whole dong. A guest hands over more than the bill: the desk confirms once, or fixes the amount. Phone and desktop widths.
for (const [name, width, height] of [['phone', 390, 900], ['desktop', 1280, 800]] as const) {
	test(`O1 ${name}: paying more than the bill asks once with both figures, keeps nothing until the desk accepts credit`, async ({ browser, baseURL }) => {
		const lan = await personPage(browser, baseURL, 'lan@hotel.com', { width, height });
		const page = lan.page;
		try {
			const guest = `Journey Overpay ${name}`;
			const id = await stayFromToday(page, guest, 1);
			const folio = () => api<{ balance: number }>(page, 'GET', `/api/reservations/${id}/folio`).then((r) => r.body);
			const due = (await folio()).balance;
			await page.goto('/today');
			await page.getByRole('row', { name: new RegExp(guest) }).getByRole('button').first().click();
			const panel = page.getByRole('dialog', { name: new RegExp(guest) });
			await panel.getByRole('button', { name: 'Money', exact: true }).click();
			const pay = async (cents: number) => {
				await panel.getByLabel('Amount').fill(String(cents));
				await panel.getByRole('button', { name: 'Take payment' }).click();
			};
			await pay(due + 5000);
			const ask = page.getByRole('dialog', { name: 'Payment is more than the bill' });
			await expect(ask).toContainText('5,000 more than the bill');
			await expect(ask).toContainText(`You entered ₫${(due + 5000).toLocaleString('en-US')}`);
			await expectCleanScreen(page, `O1 ${name} ask`);
			await ask.getByRole('button', { name: 'Change the amount' }).click();
			await expect(ask).toHaveCount(0);
			expect((await folio()).balance).toBe(due);
			await pay(due + 5000);
			await ask.getByRole('button', { name: 'Credit to return' }).click();
			await expect(ask).toHaveCount(0);
			await expect(panel.getByText(/Credit to return/).first()).toBeVisible();
			expect((await folio()).balance).toBe(-5000);
			await expectCleanScreen(page, `O1 ${name} after`);
		} finally {
			await lan.ctx.close();
		}
	});
}
