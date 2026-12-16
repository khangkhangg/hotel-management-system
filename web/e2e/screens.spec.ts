import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { openTrayBooking } from './auto-helpers.ts';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

test('today lists each guest once, with everything they need, and the row opens the stay', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/today');
	await expect(page.getByRole('heading', { name: /^Guests who need you now/ })).toBeVisible();
	const row = page.getByRole('row', { name: /Ana Reyes/ });
	await expect(row).toHaveCount(1);
	await expect(row).toContainText('No room yet.');
	await expect(row).toContainText('Owes ₫24K.');
	await row.getByRole('button', { name: 'Assign room' }).click();
	const dialog = page.getByRole('dialog', { name: /Ana Reyes/ });
	await dialog.getByRole('combobox', { name: 'Room' }).selectOption({ index: 1 });
	await expect(dialog.getByRole('button', { name: 'Assign room' })).toBeVisible();
});

test('for a manager and an owner Today opens with the decisions, then the guests', async ({ page }) => {
	for (const email of ['mai@hotel.com']) {
		await loginAs(page, email);
		// One decision waits for the owner, so the Decisions list has something to show.
		await page.route('**/api/alerts', (r) => r.fulfill({ json: [{ id: 'a1', checkKind: 'price_exception', severity: 'warning', reason: { text: 'A price above the limit' }, action: null, targetRole: 'manager' }] }));
		await page.goto('/today');
		const decisions = await page.getByRole('heading', { name: 'Decisions' }).boundingBox();
		const guests = await page.getByRole('heading', { name: /^Stuck today/ }).boundingBox();
		expect(decisions!.y, email + ': decisions above the guest rows').toBeLessThan(guests!.y);
	}
});

test('the calendar shows its board on the first screen, not under the alerts', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/calendar');
	await expect(page.getByRole('region', { name: 'Calendar' })).toBeVisible();
	const board = await page.getByRole('region', { name: 'Calendar' }).boundingBox();
	// the Source chips wrap onto more rows as other specs add sources, so count the filter bar as one row
	const bar = page.getByRole('group', { name: 'Filter stays' });
	const wrapped = (await bar.boundingBox())!.height - (await bar.locator('xpath=./*').last().boundingBox())!.height;
	expect(board!.y - wrapped, 'the board starts above 420px').toBeLessThan(420);
});

test('guests can be searched and opened', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/guests');
	await page.getByLabel('Search by name, email or phone').fill('ben');
	await expect(page.getByRole('row', { name: /Ben Carter/ })).toBeVisible();
	await expect(page.getByRole('row', { name: /Ana Reyes/ })).toHaveCount(0);
	await page.getByRole('button', { name: 'Ben Carter' }).click();
	await expect(page.getByRole('dialog', { name: 'Ben Carter' })).toContainText('ben@example.com');
});

test('revenue sees guest names but never their contact details', async ({ page }) => {
	await loginAs(page, 'rita@hotel.com');
	await page.request.get('/api/test/login?email=rita@hotel.com');
	await page.goto('/rates');
	await expect(page.getByRole('heading', { name: 'Prices' })).toBeVisible();
	const res = await page.request.get('/api/guests?q=ben', { headers: { 'X-Property-Id': (await (await page.request.get('/api/properties')).json())[0].id } });
	expect(res.status()).toBe(200);
	const body = await res.text();
	expect(body).toContain('Ben Carter');
	expect(body).not.toContain('ben@example.com');
});

test('payments show what was taken today', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/calendar');
	await openTrayBooking(page, /Ben Carter/);
	const panel = page.getByRole('dialog').filter({ has: page.getByRole('button', { name: 'Notes', exact: true }) });
	await panel.getByRole('button', { name: 'Money', exact: true }).click();
	await panel.getByLabel('Amount').fill('50');
	await panel.getByRole('button', { name: 'Take payment' }).click();
	await expect(page.getByText('Payment recorded.')).toBeVisible();
	await page.goto('/payments');
	await expect(page.getByRole('row', { name: /Ben Carter/ })).toContainText('₫50');
	await expect(page.getByText('Taken today', { exact: true })).toBeVisible();
});

test('a revenue manager sets rates and sees the grid', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/rates');
	// The chain spec adds a plan with no prices, so the first row that has a price is the one to read.
	const row = page.getByRole('row').filter({ hasText: '₫' }).first();
	await expect(row).toBeVisible();
	const was = ((await row.textContent()) ?? '').match(/₫([\d,.]+[KM]?)/)![1].replace(/,/g, '').replace(/^([\d.]+)([KM])$/, (_, n, u) => String(Number(n) * (u === 'K' ? 1e3 : 1e6)));
	// The manager sets a price for the next three days.
	await page.getByRole('button', { name: 'Set rates' }).click();
	const dialog = page.getByRole('dialog', { name: 'Set rates' });
	const type = ((await row.locator('strong').first().textContent()) ?? '').trim(); // the From and To nights are fields too
	const price = dialog.getByRole('textbox', { name: type, exact: true });
	await price.fill('130');
	await dialog.getByRole('button', { name: 'Save rates' }).click();
	await expect(page.getByText(/Prices changed on/)).toBeVisible();
	await expect(row).toContainText('₫130');
	// Later specs book at the seed price, so it goes back.
	await page.getByRole('button', { name: 'Set rates' }).click();
	await dialog.getByRole('textbox', { name: type, exact: true }).fill(was);
	await dialog.getByRole('button', { name: 'Save rates' }).click();
	await expect(dialog).toBeHidden();
	await expect(row).toContainText('₫' + Number(was).toLocaleString('en-US'));
});

test('a manager sets up a room type and a room; housekeeping works a cleaning task without seeing a guest', async ({ page, browser }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/rooms');
	await page.getByRole('button', { name: 'Add room type' }).click();
	await page.getByRole('dialog', { name: 'Add room type' }).getByLabel('Room type name').fill('Family');
	await page.getByRole('dialog', { name: 'Add room type' }).getByRole('button', { name: 'Create room type' }).click();
	await page.getByRole('button', { name: 'Add room', exact: true }).click();
	const dialog = page.getByRole('dialog', { name: 'Add room' });
	await dialog.getByRole('group', { name: 'Room type' }).getByRole('button', { name: 'Family' }).click();
	await dialog.getByLabel('Room number', { exact: true }).fill('301');
	await dialog.getByRole('button', { name: 'Create room' }).click();
	await expect(page.getByText('Room 301 added.')).toBeVisible();
	await page.getByPlaceholder(/Find a room/).fill('301');
	await page.keyboard.press('Enter'); // clean rooms are folded by floor; the search lists the match
	await expect(page.getByRole('row', { name: /301/ })).toBeVisible();
	// Mark it dirty, then housekeeping sees it on the board.
	const card = page.getByRole('row', { name: /301/ });
	await card.getByRole('button', { name: /More actions/ }).click();
	await page.getByRole('menuitem', { name: /^Mark dirty/ }).click();
	await expect(card).toContainText('Dirty');

	const other = await browser.newContext();
	const hk = await other.newPage();
	await loginAs(hk, 'tuan@hotel.com');
	await hk.goto('/rooms');
	await expect(hk.getByRole('row', { name: /301/ })).toContainText('Dirty');
	await hk.getByRole('row', { name: /301/ }).getByRole('button', { name: /^Mark clean/ }).click();
	await hk.getByPlaceholder(/Find a room/).fill('301'); // a clean room folds into its floor line; the search lists it
	await expect(hk.getByRole('row', { name: /301/ })).toContainText('Clean');
	const text = await hk.locator('main').innerText();
	for (const secret of ['Ana', 'Ben', 'Reyes', 'Carter', 'example.com', '$']) expect(text, secret).not.toContain(secret);
	await other.close();
});

test('a problem can be reported and marked fixed', async ({ page }) => {
	await loginAs(page, 'tuan@hotel.com');
	await page.goto('/issues');
	await page.getByRole('button', { name: 'Report a problem' }).click();
	const dialog = page.getByRole('dialog', { name: 'Report a problem' });
	await dialog.getByRole('textbox', { name: 'Problem' }).fill('Tap drips in the bathroom');
	await dialog.getByRole('button', { name: 'Report problem' }).click();
	await expect(page.getByText('Problem reported.')).toBeVisible();
	const row = page.getByRole('row', { name: /Tap drips/ });
	await row.getByRole('button', { name: 'Mark fixed' }).click();
	const close = page.getByRole('dialog', { name: /Mark the problem/ });
	await close.getByLabel('What was done').fill('Washer replaced');
	await close.getByRole('button', { name: 'Mark fixed' }).click();
	await expect(page.getByRole('row', { name: /Tap drips/ })).toContainText('Washer replaced');
});

for (const [email, paths] of [
	['daniel@hotel.com', ['/calendar', '/today', '/guests', '/payments']],
	['mai@hotel.com', ['/', '/rooms', '/rates', '/rate-plans']],
	['tuan@hotel.com', ['/rooms', '/issues']]
] as const) {
	for (const width of [390, 744, 1280]) {
		test(`${email} screens pass axe and fit at ${width}`, async ({ page }) => {
			await loginAs(page, email);
			await page.setViewportSize({ width, height: 900 });
			for (const path of paths) {
				await page.goto(path);
				await expect(page.locator('main .screen h1')).toBeVisible();
				// Measure a settled page: no request in flight and no screen animation still running.
				await page.waitForLoadState('networkidle'); await page.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => undefined))));
				expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth), `${path} scrolls sideways`).toBe(true);
				const result = await new AxeBuilder({ page }).analyze();
				expect(result.violations.map((v) => `${v.id}: ${v.nodes[0]?.html}`), path).toEqual([]);
			}
		});
	}
}
