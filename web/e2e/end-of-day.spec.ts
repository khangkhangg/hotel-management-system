import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

const day = {
	day: '2026-11-25',
	currency: 'VND',
	total: 8000,
	expectedCash: 5000,
	paymentCount: 2,
	pendingRefunds: 1,
	byMethod: [
		{ method: 'cash', taken: 5000, refunded: 0, amount: 5000 },
		{ method: 'card_terminal', taken: 3000, refunded: 0, amount: 3000 }
	],
	byPerson: [{ name: 'Mai Tran', amount: 8000, count: 2 }],
	close: null as null | object
};

test('F14 and M6: the desk counts the cash, explains a difference and closes the day', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	const state = { ...day };
	let posted: unknown = null;
	await page.route(/\/api\/end-of-day\?/, (r) => r.fulfill({ json: state }));
	await page.route(/\/api\/end-of-day\/close$/, (r) => {
		posted = r.request().postDataJSON();
		state.close = { closedAt: '2026-11-25T18:00:00Z', closedBy: 'Lan', expected: 5000, counted: 4500, note: 'Change from the tin' };
		return r.fulfill({ status: 204 });
	});
	await page.goto('/end-of-day');
	await expect(page.getByRole('heading', { name: 'End of day' })).toBeVisible();
	await expect(page.getByText('₫8,000').first()).toBeVisible();
	await expect(page.getByRole('row', { name: /Mai Tran/ })).toContainText('₫8,000');
	await expect(page.getByText('1 refund is still waiting for a manager.')).toBeVisible();
	const close = page.getByRole('button', { name: 'Close day' });
	await expect(close).toBeDisabled();
	await expect(page.getByText('Enter the cash you counted.')).toBeVisible(); // a disabled button says why
	await expect(page.getByText(/Taken counts every payment method/)).toBeVisible();
	await page.getByLabel('Counted cash').fill('4500');
	await expect(page.getByText('Short by ₫500.')).toBeVisible();
	await expect(close).toBeDisabled(); // a difference needs a note
	await page.getByLabel('Note about the difference').fill('Change from the tin');
	await expect(close).toBeEnabled();
	await close.click();
	await expect(page.getByText('Day closed', { exact: true }).first()).toBeVisible();
	expect(posted).toMatchObject({ counted: 4500, note: 'Change from the tin' });
	await expect(page.getByRole('button', { name: 'Reopen day' })).toHaveCount(0); // only a manager reopens
});

test('a manager can reopen a closed day', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	let reopened = false;
	await page.route(/\/api\/end-of-day\?/, (r) =>
		r.fulfill({ json: { ...day, close: reopened ? null : { closedAt: '2026-11-25T18:00:00Z', closedBy: 'Lan', expected: 5000, counted: 5000, note: '' } } })
	);
	await page.route(/\/api\/end-of-day\/reopen$/, (r) => {
		reopened = true;
		return r.fulfill({ status: 204 });
	});
	await page.goto('/end-of-day');
	await page.getByRole('button', { name: 'Reopen day' }).click();
	await page.getByLabel('Why reopen?').fill('Card payment missing');
	await page.getByRole('dialog').getByRole('button', { name: 'Reopen day' }).click();
	await expect(page.getByRole('button', { name: 'Close day' })).toBeVisible();
});

// The next two open seeded stays and fake only the preview answer, so they change nothing and need no free room.
test('F10 and F12: the cancel dialog says what the policy charges and refunds before anything is confirmed', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.route(/\/api\/reservations\/[^/]+\/cancel-preview$/, (r) =>
		r.fulfill({ json: { free: false, what: 'Late cancellation fee', fee: 10000, paid: 15000, owed: 0, refund: 5000, currency: 'VND' } })
	);
	await page.goto('/today');
	const arriving = page.getByRole('row').filter({ has: page.getByRole('button', { name: /^(Assign room|Check in)$/ }) }).first();
	await arriving.getByRole('button').first().click();
	const panel = page.getByRole('dialog');
	await panel.getByRole('button', { name: 'More actions' }).click();
	await panel.getByRole('menuitem', { name: 'Cancel booking' }).click();
	await expect(page.getByText('Late cancellation fee: ₫10,000 will be charged.')).toBeVisible();
	await expect(page.getByText('₫5,000 goes back to the guest.', { exact: false })).toBeVisible();
	await page.getByRole('button', { name: 'Keep booking' }).click();
});

test('F10: a check-out after the cut-off shows the late fee before it is confirmed and says it was added', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	await page.route(/\/api\/reservations\/[^/]+\/check-out-preview$/, (r) => r.fulfill({ json: { late: true, fee: 3000, cutoff: '12:00', currency: 'VND' } }));
	await page.route(/\/api\/reservations\/[^/]+\/check-out$/, (r) => r.fulfill({ status: 204 }));
	await page.goto('/today');
	// Any stay will do: the answer is patched to say the guest is in the house.
	await page.route(/\/api\/reservations\/[^/]+$/, async (r) => {
		const res = await r.fetch();
		await r.fulfill({ response: res, json: { ...(await res.json()), status: 'checked_in' } });
	});
	const arriving = page.getByRole('row').filter({ has: page.getByRole('button', { name: /^(Assign room|Check in)$/ }) }).first();
	await arriving.getByRole('button').first().click();
	const panel = page.getByRole('dialog').first();
	await panel.getByRole('button', { name: 'Check out' }).click();
	// The folio has a balance, so the desk is asked once about the money before the late fee.
	await page.getByRole('dialog', { name: 'Check out with money owed?' }).getByRole('button', { name: 'Check out anyway' }).click();
	const ask = page.getByRole('dialog', { name: /^Check out (?!with)/ });
	await expect(ask.getByText('A late fee of ₫3,000 will be added to the folio.', { exact: false })).toBeVisible();
	await ask.getByRole('button', { name: 'Keep the guest in' }).click();
	await expect(panel.getByRole('button', { name: 'Check out' })).toBeVisible();
	await panel.getByRole('button', { name: 'Check out' }).click();
	await page.getByRole('dialog', { name: 'Check out with money owed?' }).getByRole('button', { name: 'Check out anyway' }).click();
	await page.getByRole('button', { name: 'Check out and add ₫3,000' }).click();
	await expect(page.getByText('Checked out. A late fee of ₫3,000 was added to the folio.')).toBeVisible();
	// A reload still being patched would fail the next test.
	await page.unrouteAll({ behavior: 'ignoreErrors' });
});
