import { expect, test, type Page } from '@playwright/test';
import { api, personPage } from './auto-helpers';

// The e2e hotel is in Vietnam, so each text is needed in English, Vietnamese and Russian.
const languages = ['English', 'Vietnamese', 'Russian'];

const row = (page: Page, name: string) => page.getByRole('listitem').filter({ hasText: name });

async function switchOffAgain(page: Page) {
	await api(page, 'PUT', '/api/messages/automatic/room_ready', { enabled: false });
}

test('a manager checks a text in every language, then switches the message on', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const mgr = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	const page = mgr.page;
	try {
		await page.goto('/messages');
		await expect(page.getByRole('heading', { name: 'Messages' })).toBeVisible();
		await expect(page.getByRole('button', { name: 'Automatic 6' })).toHaveAttribute('aria-pressed', 'true');
		// No check on the send counts: earlier specs send messages, this rule's among them.

		const ready = row(page, 'Room ready');
		await expect(ready.getByRole('switch')).toBeDisabled();
		await expect(ready).toContainText('Needs a person to check the text first');
		await expect(row(page, 'Booking confirmation')).toContainText('Always on');
		// The page says how guests really get each message, and offers no WhatsApp.
		await expect(ready).toContainText('Booking page chat');
		await expect(row(page, 'Reconfirm')).toContainText('Email');
		await row(page, 'Reconfirm').getByRole('button', { name: 'Edit' }).click();
		await expect(page.getByRole('dialog')).toContainText('Sent by email');
		await expect(page.getByRole('dialog').getByRole('button', { name: 'WhatsApp' })).toHaveCount(0);
		await page.keyboard.press('Escape');

		await ready.getByRole('button', { name: 'Edit' }).click();
		await page.getByRole('button', { name: 'Edit the words' }).click();
		for (const l of languages) {
			await page.getByRole('button', { name: l, exact: true }).click();
			await page.getByLabel('Text').fill(`Your room is ready (${l}). Booking {booking code}.`);
			await page.getByRole('button', { name: 'Save text' }).click();
			await expect(page.getByText('Not checked yet')).toBeVisible();
			await page.getByRole('button', { name: 'Mark as checked' }).click();
			await expect(page.getByText(/Checked by/)).toBeVisible();
		}
		await page.keyboard.press('Escape');

		await expect(ready.getByRole('switch')).toBeEnabled();
		await ready.getByRole('switch').click();
		await expect(page.getByRole('dialog', { name: 'Switch on Room ready?' })).toContainText('when their room is marked clean');
		await page.getByRole('button', { name: 'Switch on' }).click();
		await expect(ready.getByRole('switch')).toHaveAttribute('aria-checked', 'true');
		await page.reload();
		await expect(row(page, 'Room ready').getByRole('switch')).toHaveAttribute('aria-checked', 'true');

		// An unknown field is refused where the person can read why.
		await row(page, 'Room ready').getByRole('button', { name: 'Edit' }).click();
		await page.getByRole('button', { name: 'Edit the words' }).click();
		await page.getByLabel('Text').fill('Hi {passport number}');
		await page.getByRole('button', { name: 'Save text' }).click();
		await expect(page.getByRole('alert')).toContainText('passport number');
	} finally {
		await switchOffAgain(page);
		await mgr.ctx.close();
	}
});

test('a new template and the Sent tab', async ({ browser, baseURL }) => {
	const mgr = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	try {
		await mgr.page.goto('/messages');
		await mgr.page.getByRole('button', { name: /^Templates/ }).click();
		await mgr.page.getByRole('button', { name: 'New template' }).click();
		await mgr.page.getByLabel('Template name').fill('Deposit reminder');
		await mgr.page.getByRole('button', { name: 'Create template' }).click();
		await expect(mgr.page.getByRole('dialog').getByText('Deposit reminder')).toBeVisible();
		await mgr.page.keyboard.press('Escape');
		await expect(mgr.page.getByRole('table', { name: 'Templates' })).toContainText('Sent by hand from a booking');
		await mgr.page.getByRole('button', { name: 'Sent', exact: true }).click();
		await expect(mgr.page.getByRole('heading', { name: /No messages sent yet|Messages sent/ }).or(mgr.page.getByRole('table', { name: 'Messages sent' }))).toBeVisible();
	} finally {
		await mgr.ctx.close();
	}
});

test('the front desk reads but cannot change, and housekeeping has no access', async ({ browser, baseURL }) => {
	const desk = await personPage(browser, baseURL, 'lan@hotel.com', { width: 1280, height: 900 });
	const hk = await personPage(browser, baseURL, 'tuan@hotel.com', { width: 390, height: 900 });
	try {
		await desk.page.goto('/messages');
		await expect(desk.page.getByText('Owners and managers change these')).toBeVisible();
		await expect(row(desk.page, 'Reconfirm').getByRole('switch')).toBeDisabled();
		await expect(row(desk.page, 'Reconfirm').getByRole('button', { name: 'View' })).toBeVisible();
		expect((await api(desk.page, 'PUT', '/api/messages/automatic/reconfirm', { enabled: false })).status).toBe(403);
		expect((await api(hk.page, 'GET', '/api/messages/automatic')).status).toBe(403);
		await hk.page.goto('/messages');
		await expect(hk.page.getByRole('heading', { name: 'You cannot open Messages' })).toBeVisible();
	} finally {
		await desk.ctx.close();
		await hk.ctx.close();
	}
});

for (const width of [390, 744, 1280]) {
	test(`Messages does not scroll sideways at ${width}`, async ({ browser, baseURL }) => {
		const mgr = await personPage(browser, baseURL, 'mai@hotel.com', { width, height: 900 });
		try {
			await mgr.page.goto('/messages');
			await expect(mgr.page.getByRole('heading', { name: 'Messages' })).toBeVisible();
			for (const tab of [/^Automatic/, /^Templates/, 'Sent']) {
				await mgr.page.getByRole('button', { name: tab, exact: typeof tab === 'string' }).first().click();
				expect(await mgr.page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth), `scrolls sideways at ${width}`).toBe(true);
			}
			await mgr.page.getByRole('button', { name: /^Automatic/ }).click();
			await row(mgr.page, 'Reconfirm').getByRole('button', { name: 'Edit' }).click();
			const box = await mgr.page.getByRole('dialog').boundingBox();
			expect(box && box.x >= 0 && box.x + box.width <= width + 1).toBe(true);
			// Controls are 44px on a phone and a tablet. The desktop uses the compact 36px.
			for (const b of width < 1280 ? await mgr.page.getByRole('dialog').getByRole('button').all() : []) {
				const r = await b.boundingBox();
				if (r) expect(r.height, 'controls are at least 44px').toBeGreaterThanOrEqual(43);
			}
		} finally {
			await mgr.ctx.close();
		}
	});
}

test('three messages show the one number that tells whether they work', async ({ browser, baseURL }) => {
	const mgr = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	const rule = (kind: string, extra: object = {}) => ({ kind, enabled: true, always: false, locked: false, missing: [], days: 2, timed: false, channel: 'email', sent: 3, bounced: 0, filledIn: 0, reviews: 0, waiting: 0, ...extra });
	try {
		await mgr.page.route('**/api/messages/automatic', (r) =>
			r.fulfill({ json: { country: 'VN', languages: ['en'], canEdit: true, items: [rule('booking_confirmation'), rule('checkin_invite', { filledIn: 4 }), rule('reconfirm'), rule('room_ready'), rule('review_request', { reviews: 2 }), rule('waiting_list', { waiting: 1 })] } })
		);
		await mgr.page.goto('/messages');
		await expect(row(mgr.page, 'Online check-in invite')).toContainText('4 filled in');
		await expect(row(mgr.page, 'Review request')).toContainText('2 left a review');
		await expect(row(mgr.page, 'Waiting list')).toContainText('1 waiting for a room');
		await expect(row(mgr.page, 'Room ready')).not.toContainText('filled in');
	} finally {
		await mgr.ctx.close();
	}
});

test('the page reads right to left', async ({ browser, baseURL }) => {
	const mgr = await personPage(browser, baseURL, 'mai@hotel.com', { width: 390, height: 900 });
	try {
		await mgr.page.goto('/messages');
		await mgr.page.evaluate(() => document.documentElement.setAttribute('dir', 'rtl'));
		expect(await mgr.page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)).toBe(true);
	} finally {
		await mgr.ctx.close();
	}
});
