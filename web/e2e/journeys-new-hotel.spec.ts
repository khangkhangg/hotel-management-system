import { expect, test } from '@playwright/test';
import { actsUsed, countActs } from './budget';
import { expectCleanScreen } from './journey-checks';

// X1: a hotel that does not exist yet becomes one that holds a first booking, using only the screens.
// Typing is free; every click, tap and command key counts. Opening the emailed link and going back each count as one.
test('X1: sign up, set up from the checklist and take the first booking in 40 clicks', async ({ browser, baseURL }) => {
	test.setTimeout(240_000);
	const ctx = await browser.newContext({ baseURL, viewport: { width: 1280, height: 900 } });
	const page = await ctx.newPage();
	let outsideClicks = 0;
	const row = (name: string) => page.getByRole('listitem').filter({ has: page.getByRole('button', { name, exact: true }) });
	const toChecklist = async () => {
		outsideClicks++;
		await page.goBack();
		await expect(page.getByRole('heading', { name: 'Setup', level: 1 })).toBeVisible();
	};
	const email = 'owner@harbour.example';
	try {
		await countActs(page);

		// Sign up. The link in the email proves the address; the password step ends with a code, like every sign-in.
		await page.goto('/sign-up');
		await page.getByLabel('Hotel name').fill('Journey Harbour');
		await page.getByLabel('Your email').fill(email);
		await page.getByRole('button', { name: 'Create hotel' }).click();
		await expect(page.getByRole('heading', { name: 'Check your email' })).toBeVisible();
		const link = (await (await page.request.get(`/api/test/last-link?email=${email}`)).text()).trim();
		outsideClicks += 1 + (await actsUsed(page)); // the link, and what was counted on this page before it is left
		await page.goto(link);
		await page.getByLabel('Your name').fill('Harbour Owner');
		await page.getByLabel('Choose a password').fill('twelve chars ok');
		await page.getByRole('button', { name: 'Create account' }).click();
		await expect(page.getByRole('heading', { name: 'Enter the code we emailed you' })).toBeVisible();
		await page.getByLabel('Code').fill((await (await page.request.get(`/api/test/last-code?email=${email}`)).text()).trim());
		await page.getByRole('button', { name: 'Continue' }).click();

		// A hotel with no rooms says what to do first, and the checklist counts what is done.
		// The new owner lands in the setup wizard; its own skip control leads to the checklist.
		await expect(page).toHaveURL(/\/welcome/);
		await page.getByRole('button', { name: 'Leave setup for now' }).click();
		await expect(page.getByText('0 of 6 done')).toBeVisible();

		await row('Property and rooms').getByRole('link', { name: 'Set up' }).click();
		await page.getByRole('button', { name: 'Add room type' }).first().click();
		await page.getByLabel('Room type name').fill('Standard');
		await page.getByRole('button', { name: 'Create room type' }).click();
		await expect(page.getByText('Room type Standard added.')).toBeVisible(); // the dialog is closed before the next click
		await page.getByRole('button', { name: 'Add room', exact: true }).first().click();
		await page.getByRole('textbox', { name: 'Room number', exact: true }).fill('101');
		await page.getByRole('button', { name: 'Create room' }).click();
		await expect(page.getByRole('row', { name: /101/ })).toBeVisible();
		await toChecklist();
		await expect(row('Property and rooms')).toContainText('Done');

		await row('Room types and prices').getByRole('link', { name: 'Set up' }).click();
		await page.getByRole('button', { name: 'New rate plan' }).first().click();
		await page.getByLabel('Name').fill('Flexible');
		await page.getByRole('button', { name: 'Create plan' }).click();
		await page.getByRole('link', { name: 'Set rates' }).first().click();
		await page.getByRole('button', { name: 'Set rates' }).first().click();
		await page.getByLabel('Standard').fill('80');
		await page.getByRole('button', { name: 'Save rates' }).click();
		await expect(page.getByText(/^Prices changed on /)).toBeVisible();
		outsideClicks++; // back to the plans list, then the checklist
		await page.goBack();
		await toChecklist();
		await expect(row('Room types and prices')).toContainText('Done');

		await row('Staff').getByRole('link', { name: 'Set up' }).click();
		await page.getByRole('button', { name: 'Invite user' }).first().click();
		await page.getByLabel('Email').fill('desk@harbour.example');
		await page.getByRole('button', { name: 'Send invite' }).click();
		await expect(page.getByText('Invite sent to desk@harbour.example.')).toBeVisible();
		await toChecklist();
		await expect(row('Staff')).toContainText('Done');

		await row('Payment methods').getByRole('link', { name: 'Set up' }).click();
		await page.getByLabel('Offer this to guests').first().check({ force: true });
		await page.getByRole('button', { name: 'Save' }).first().click();
		await expect(page.getByText('Saved', { exact: true })).toBeVisible();
		await toChecklist();
		await expect(row('Payment methods')).toContainText('Done');

		await row('Booking site').getByRole('link', { name: 'Set up' }).click();
		await page.getByRole('button', { name: 'Edit amenities' }).click();
		await page.getByRole('group', { name: 'Amenities' }).getByRole('checkbox').first().check({ force: true });
		await page.getByRole('dialog', { name: 'Amenities' }).getByRole('button', { name: 'Save', exact: true }).click();
		await expect(page.getByText('The amenities are saved.')).toBeVisible();
		await toChecklist();
		await expect(row('Booking site')).toContainText('Done');
		await expect(page.getByText('5 of 10 required steps done', { exact: false }).first()).toBeVisible();

		// The first booking, from the Calendar: the owner's Today has no New booking.
		await page.getByRole('link', { name: 'Calendar' }).first().click();
		await page.getByRole('button', { name: 'New booking', exact: true }).click();
		const dialog = page.getByRole('dialog', { name: 'New booking' });
		await dialog.getByLabel('Guest name').fill('First Guest');
		await expect(dialog.getByText('Available.')).toBeVisible();
		await dialog.getByRole('button', { name: 'Create booking' }).click();
		await expect(page.getByRole('dialog', { name: /First Guest/ })).toBeVisible();

		const used = (await actsUsed(page)) + outsideClicks;
		expect(used, `X1 took ${used} clicks, budget is 40`).toBeLessThanOrEqual(40);
		await expectCleanScreen(page, 'X1');
	} finally {
		await ctx.close();
	}
});
