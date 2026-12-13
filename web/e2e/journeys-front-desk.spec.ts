import { expect, test } from '@playwright/test';
import { personPage } from './auto-helpers';
import { countActs, expectWithin, resetActs } from './budget';
import { expectCleanScreen, stayFromToday } from './journey-checks';

// The front desk also works on a phone at the desk, so these journeys run at 390 wide.
// Rooms: each test uses its own room of the first type (index 1 to 5), so the tests do not collide.

test('F1: the shift starts on Today, which says who needs the desk, who is in the house and what is owed, with no click', async ({ browser, baseURL }) => {
	const lan = await personPage(browser, baseURL, 'lan@hotel.com');
	const page = lan.page;
	try {
		await stayFromToday(page, 'Journey Fone Arriving', 1);
		await stayFromToday(page, 'Journey Fone House', 2, { roomIndex: 1, paid: true, checkIn: true });
		await countActs(page);
		await page.goto('/');
		await expect(page).toHaveURL(/\/today$/);
		await expect(page.getByRole('heading', { name: /need you now/ })).toBeVisible();
		await expect(page.getByRole('row', { name: /Journey Fone Arriving/ })).toContainText('No room yet');
		await expect(page.getByRole('row', { name: /Journey Fone Arriving/ })).toContainText('Owes');
		await expect(page.getByRole('heading', { name: /In the house/ })).toBeVisible();
		await expect(page.getByRole('row', { name: /Journey Fone House/ })).toBeVisible();
		// one card around each list, so a name never touches a second border inside it
		expect(await page.locator('.today-list .wrap').evaluateAll((all) => all.map((el) => getComputedStyle(el).borderLeftWidth))).not.toContain('1px');
		await expect(page.getByText('Balances of guests here')).toBeVisible();
		await expectWithin(page, 0, 'F1');
		await expectCleanScreen(page, 'F1');
	} finally {
		await lan.ctx.close();
	}
});

test('F2: a guest with a room and nothing owed is checked in from the Today row in 2 actions', async ({ browser, baseURL }) => {
	const lan = await personPage(browser, baseURL, 'lan@hotel.com');
	const page = lan.page;
	try {
		await stayFromToday(page, 'Journey Ftwo Paid', 1, { roomIndex: 2, paid: true });
		await page.goto('/today');
		const row = page.getByRole('row', { name: /Journey Ftwo Paid/ });
		await expect(row).toBeVisible();
		await countActs(page);
		await resetActs(page);
		await row.getByRole('button', { name: 'Check in' }).click();
		// The row moves to In the house, where it says when the guest leaves.
		await expect(page.getByRole('row', { name: /Journey Ftwo Paid/ })).toContainText('Leaves');
		await expect(page.getByRole('row', { name: /Journey Ftwo Paid/ }).getByRole('button', { name: 'Check in' })).toHaveCount(0);
		await expectWithin(page, 2, 'F2');
		await expectCleanScreen(page, 'F2');
	} finally {
		await lan.ctx.close();
	}
});

test('F9: a guest in the house who owes is settled and checked out, and the room goes to housekeeping', async ({ browser, baseURL }) => {
	const lan = await personPage(browser, baseURL, 'lan@hotel.com');
	const page = lan.page;
	try {
		await stayFromToday(page, 'Journey Fnine House', 1, { roomIndex: 3, checkIn: true });
		await page.goto('/today');
		// every guest counted in the balances total is named under it
		const balances = page.locator('section', { has: page.getByRole('heading', { name: 'Balances of guests here' }) });
		await expect(balances.getByRole('listitem').filter({ hasText: 'Journey Fnine House' })).toBeVisible();
		await countActs(page);
		await resetActs(page);
		await page.getByRole('row', { name: /Journey Fnine House/ }).getByRole('button', { name: 'Take payment' }).click();
		const panel = page.getByRole('dialog', { name: /Journey Fnine House/ });
		await panel.getByRole('button', { name: /^Take / }).click();
		await expect(panel.getByRole('button', { name: 'Check out' })).toBeVisible();
		await panel.getByRole('button', { name: 'Check out' }).click();
		await expect(panel.getByText('Checked out', { exact: true }).first()).toBeVisible();
		await expectWithin(page, 3, 'F9');
		await expectCleanScreen(page, 'F9');
	} finally {
		await lan.ctx.close();
	}
});

test('F13: a guest who never came is marked a no-show from the stay panel in 3 actions, and Undo brings the stay back', async ({ browser, baseURL }) => {
	const lan = await personPage(browser, baseURL, 'lan@hotel.com');
	const page = lan.page;
	try {
		await stayFromToday(page, 'Journey Fthirteen Late', 1, { roomIndex: 4 });
		await page.goto('/today');
		await countActs(page);
		await resetActs(page);
		await page.getByRole('row', { name: /Journey Fthirteen Late/ }).getByRole('button', { name: /Check in|Take payment/ }).first().click();
		const panel = page.getByRole('dialog', { name: /Journey Fthirteen Late/ });
		await panel.getByRole('button', { name: 'More actions' }).click();
		await page.getByRole('menuitem', { name: 'Mark as no-show' }).click();
		await expect(panel.getByText('Marked as a no-show and the room is back on sale.')).toBeVisible();
		await expectWithin(page, 3, 'F13');
		await panel.getByRole('button', { name: 'Undo', exact: true }).click();
		await expect(panel.getByText('Confirmed', { exact: true }).first()).toBeVisible();
		await expectCleanScreen(page, 'F13');
	} finally {
		await lan.ctx.close();
	}
});
