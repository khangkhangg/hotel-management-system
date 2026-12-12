import { expect, test } from '@playwright/test';
import { personPage } from './auto-helpers';
import { countActs, expectWithin, resetActs } from './budget';
import { expectCleanScreen, refundWaiting } from './journey-checks';

// The manager works on a tablet (744), the owner at a desk (1280). Each test books its own guest in its own room.

for (const who of [
	{ id: 'M1 and M2', email: 'mai@hotel.com', width: 744, guest: 'Journey Mtwo Refund', room: 5, action: 2 },
	{ id: 'O2', email: 'owner@hotel.com', width: 1280, guest: 'Journey Otwo Refund', room: 6, action: 2 }
]) {
	test(`${who.id}: a refund that waits for ${who.email.split('@')[0]} is the first thing on Today, and one click decides it`, async ({ browser, baseURL }) => {
		const guest = `${who.guest} ${Date.now().toString(36).slice(-4)}`;
		const desk = await personPage(browser, baseURL, 'lan@hotel.com');
		const boss = await personPage(browser, baseURL, who.email, { width: who.width, height: 900 });
		const page = boss.page;
		try {
			await refundWaiting(desk.page, guest, who.room);
			await countActs(page);
			await page.goto('/today');
			// The decision comes before the day's chores, and it names the guest, the amount and the reason.
			const waiting = page.getByRole('heading', { name: /Refunds waiting/ });
			const row = page.getByRole('table', { name: 'Refunds waiting' }).getByRole('row', { name: new RegExp(guest) });
			await expect(row).toContainText('Guest unhappy with the room');
			// The owner has no day lists; her tiles are what follows the decisions.
			const chores = who.id === 'O2' ? page.getByRole('list', { name: 'Today so far' }) : page.getByRole('region', { name: /Stuck today|need you now/ }).first();
			const stuck = await chores.boundingBox();
			expect((await waiting.boundingBox())!.y, 'the refund is above the day lists').toBeLessThan(stuck!.y);
			await resetActs(page);
			await row.getByRole('button', { name: /Approve/ }).click();
			await page.getByRole('dialog').getByRole('button', { name: /^Approve / }).click(); // the panel confirms the amount first
			await expect(row).toHaveCount(0);
			await expectWithin(page, who.action, who.id);
			await expectCleanScreen(page, who.id);
		} finally {
			await desk.ctx.close();
			await boss.ctx.close();
		}
	});
}
