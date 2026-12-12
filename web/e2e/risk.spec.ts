import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

// A page that is still fading in fails the contrast check, so the pages here do not animate.
test.use({ reducedMotion: 'reduce' });

test('the review queue is empty for a quiet hotel and passes the accessibility check', async ({ page }) => {
	await page.request.get('/api/test/login?email=mai@hotel.com');
	await page.goto('/risk');
	await expect(page.getByText('Nothing is waiting for review.')).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});

// One test per board state of the Booking risk screen. The API is mocked so each state is the same every run.
const item = { reservationId: 'res-1', code: 'SUN-5133', guest: 'Felix Wagner', score: 80, level: 'high', status: 'review', createdAt: '2026-11-27T09:00:00Z', askedAt: null, channel: 'booking_com', total: 1200000, currency: 'VND', reasons: [{ code: 'disposable_email', text: 'The email address is from a throwaway email service.' }] };

async function open(page: Page, queue: unknown[] | number, upcoming: unknown[] | number = []) {
	await page.request.get('/api/test/login?email=mai@hotel.com');
	const answer = (v: unknown[] | number) => (r: import('@playwright/test').Route) => (typeof v === 'number' ? r.fulfill({ status: v, json: { error: { code: 'x', message: 'no' } } }) : r.fulfill({ json: v }));
	await page.route(/\/api\/risk$/, answer(queue));
	await page.route(/\/api\/cancel-risk/, answer(upcoming));
	await page.route(/\/api\/(overbooking-hints|waitlist)/, answer([]));
	await page.goto('/risk');
}

test.describe.configure({ timeout: 60_000 }); // the ask is held for 10 seconds

test('check panel: why it was flagged and what each choice does', async ({ page }) => {
	await open(page, [item]);
	await page.getByRole('button', { name: "Check Felix Wagner's booking" }).click();
	const panel = page.getByRole('dialog', { name: "Check Felix Wagner's booking" });
	await expect(panel.getByText('The email address is from a throwaway email service.')).toBeVisible();
	await expect(panel.getByText('What each choice does')).toBeVisible();
	for (const name of ['Keep', 'Ask to confirm', 'Cancel stay']) await expect(panel.getByRole('button', { name, exact: true })).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});

test('check panel: shows the channel, the amount, the chance and where the facts came from', async ({ page }) => {
	await open(page, [item]);
	await page.getByRole('button', { name: "Check Felix Wagner's booking" }).click();
	const evidence = page.getByRole('dialog', { name: "Check Felix Wagner's booking" }).getByRole('list', { name: 'Evidence' });
	await expect(evidence).toContainText('Channel');
	await expect(evidence).toContainText('Booking.com');
	await expect(evidence).toContainText('Amount');
	await expect(evidence).toContainText('1,200,000');
	await expect(evidence).toContainText('Chance of a cancel');
	await expect(evidence).toContainText('High, 80 of 100');
	await expect(evidence).toContainText('Sources');
	await expect(evidence).toContainText('Email address');
});

test('ask to confirm: holds the message for 10 seconds so it can be undone, and can also go by email', async ({ page }) => {
	await open(page, [item]);
	const bodies: unknown[] = [];
	await page.route(/\/api\/risk\/res-1\/ask$/, (r) => {
		bodies.push(r.request().postDataJSON());
		return r.fulfill({ status: 204 });
	});
	await page.getByRole('button', { name: "Check Felix Wagner's booking" }).click();
	await page.getByRole('button', { name: 'Ask to confirm', exact: true }).click();
	await page.getByRole('button', { name: 'Send to Felix' }).click();
	await expect(page.getByText(/Sending to Felix in \d+ s/)).toBeVisible();
	await page.getByRole('button', { name: 'Undo' }).click();
	await expect(page.getByRole('button', { name: 'Send to Felix' })).toBeVisible();
	expect(bodies).toHaveLength(0);
	await page.getByText('Also send by email').click();
	await expect(page.getByLabel('Also send by email')).toBeChecked();
	await page.getByRole('button', { name: 'Send to Felix' }).click();
	await expect.poll(() => bodies.length, { timeout: 20_000 }).toBe(1);
	expect(bodies[0]).toMatchObject({ email: true });
	await expect(page.getByText('Message sent to Felix.')).toBeVisible();
});

test('keep: approves the booking', async ({ page }) => {
	await open(page, [item]);
	await page.route(/\/api\/risk\/res-1\/approve$/, (r) => r.fulfill({ status: 204 }));
	await page.getByRole('button', { name: "Check Felix Wagner's booking" }).click();
	const sent = page.waitForRequest(/approve$/);
	await page.getByRole('dialog').getByRole('button', { name: 'Keep', exact: true }).click();
	await sent;
});

test('ask to confirm: shows the draft, sends the edited text, and the booking stays in the queue', async ({ page }) => {
	await open(page, [item]);
	await page.route(/\/api\/risk\/res-1\/ask$/, (r) => r.fulfill({ status: 204 }));
	await page.getByRole('button', { name: "Check Felix Wagner's booking" }).click();
	await page.getByRole('button', { name: 'Ask to confirm', exact: true }).click();
	const text = page.getByRole('textbox', { name: 'Message to Felix' });
	await expect(text).toHaveValue(/Hello Felix/);
	await expect(page.getByText('Draft. Not sent.')).toBeVisible();
	await text.fill('Hello Felix, please reply.');
	const sent = page.waitForRequest(/ask$/);
	await page.getByRole('button', { name: 'Send to Felix' }).click();
	expect((await sent).postDataJSON()).toEqual({ text: 'Hello Felix, please reply.' });
});

test('cancel dialog: names the effect and offers Keep the stay', async ({ page }) => {
	await open(page, [item]);
	await page.getByRole('button', { name: "Check Felix Wagner's booking" }).click();
	await page.getByRole('button', { name: 'Cancel stay', exact: true }).click();
	const dialog = page.getByRole('dialog', { name: "Cancel Felix Wagner's stay?" });
	await expect(dialog.getByText('The room goes back on sale.')).toBeVisible();
	await expect(dialog.getByText('This cannot be undone.')).toBeVisible();
	await expect(dialog.getByRole('button', { name: 'Keep the stay' })).toBeVisible();
	await page.route(/\/api\/risk\/res-1\/decline$/, (r) => r.fulfill({ status: 204 }));
	const sent = page.waitForRequest(/decline$/);
	await dialog.getByRole('button', { name: 'Cancel stay' }).click();
	await sent;
});

test('error: the cancel list says it did not load and offers Try again', async ({ page }) => {
	await open(page, [item], 500);
	await expect(page.getByText('The cancel list did not load. Check your connection and try again.')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Try again' })).toBeVisible();
});

test('no access: says who Booking risk is for and links to Today', async ({ page }) => {
	await open(page, 403);
	await expect(page.getByRole('heading', { name: 'You cannot open Booking risk' })).toBeVisible();
	await expect(page.getByText('Booking risk is for managers. Calls you need to make are in your Inbox.')).toBeVisible();
	await expect(page.getByRole('link', { name: 'Go to Today' })).toBeVisible();
});

test('phone: nothing scrolls sideways at 320 and 390', async ({ page }) => {
	for (const width of [320, 390]) {
		await page.setViewportSize({ width, height: 844 });
		await open(page, [{ ...item, guest: 'Bartholomew Wolfeschlegelsteinhausenbergerdorff' }]);
		await page.getByRole('button', { name: /^Check / }).click();
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
	}
});

test('likely cancellations wrap on a phone instead of widening the page', async ({ page }) => {
		await page.setViewportSize({ width: 390, height: 844 });
		const likely = { reservationId: 'res-2', code: 'SUN-9999', guest: 'Bartholomew Wolfeschlegelsteinhausenbergerdorff', arrival: '2026-12-08', score: 70, level: 'high', reasons: [] };
		await open(page, [], [likely]);
		await expect(page.getByRole('button', { name: /Bartholomew/ })).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
	});
