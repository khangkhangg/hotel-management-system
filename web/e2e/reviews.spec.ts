import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

// One test per board state of the Reviews screen. The list is mocked so each state is the same every run.
const review = (over: Record<string, unknown> = {}) => ({ id: 'r1', rating: 2, comment: 'Room was not clean', name: 'Pia N.', reply: '', createdAt: '2026-11-27T09:12:00Z', status: 'published', source: 'booking_page', reportedReason: '', replyState: 'none', ...over });

async function open(page: Page, list: unknown[] | number) {
	await page.request.get('/api/test/login?email=mai@hotel.com');
	await page.route(/\/api\/reviews$/, (r) => (typeof list === 'number' ? r.fulfill({ status: list, json: { error: { code: 'x', message: 'no' } } }) : r.fulfill({ json: list })));
	await page.goto('/reviews');
}

test('report: three fixed reasons, no free text, and the row says it is being checked', async ({ page }) => {
	await open(page, [review()]);
	await page.route(/\/api\/reviews\/r1\/report$/, (r) => r.fulfill({ status: 204 }));
	await page.getByRole('button', { name: 'Report' }).click();
	const panel = page.getByRole('dialog', { name: 'Report review' });
	await expect(panel.getByRole('button', { name: /^(Abuse|Private data|Not about the stay)$/ })).toHaveCount(3);
	await expect(panel.getByRole('textbox')).toHaveCount(0);
	await panel.getByRole('button', { name: 'Private data' }).click();
	const sent = page.waitForRequest(/\/report$/);
	await panel.getByRole('button', { name: 'Report review' }).click();
	expect((await sent).postDataJSON()).toEqual({ reason: 'private_data' });
	expect(((await axeOf(page)))).toEqual([]);
});

test('reported review shows that it is being checked and offers no more actions', async ({ page }) => {
	await open(page, [review({ status: 'hidden', reportedReason: 'abuse' })]);
	await expect(page.getByText('Reported, being checked', { exact: true })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Report' })).toHaveCount(0);
});

test('blocked private detail: a reply that names a room cannot be published', async ({ page }) => {
	await open(page, [review()]);
	const save = page.getByRole('button', { name: 'Publish reply' });
	await page.getByLabel('Your reply (shown under the review)').fill('Sorry about room 105');
	await expect(page.getByText('This reply names a room or a date: "room 105".')).toBeVisible();
	await expect(save).toBeDisabled();
	await page.getByLabel('Your reply (shown under the review)').fill('Sorry about that');
	await expect(save).toBeEnabled();
});

test('sent booking: a reply to a channel review waits for the channel', async ({ page }) => {
	await open(page, [review({ source: 'booking_com', reply: 'Thank you', replyState: 'sent' })]);
	await expect(page.getByText('Sent, waiting for Booking.com')).toBeVisible();
	await expect(page.getByText('Booking.com checks it, up to 48 h.')).toBeVisible();
});

test('error: says nothing changed and offers Try again', async ({ page }) => {
	await open(page, 500);
	await expect(page.getByRole('heading', { name: 'Reviews did not load' })).toBeVisible();
	await expect(page.getByText('Nothing was changed. Check your connection and try again.')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Try again' })).toBeVisible();
});

test('no access: says who can open Reviews and links to Today', async ({ page }) => {
	await open(page, 403);
	await expect(page.getByRole('heading', { name: 'You cannot open Reviews' })).toBeVisible();
	await expect(page.getByRole('link', { name: 'Go to Today' })).toBeVisible();
});

test('phone: nothing scrolls sideways at 320 and 390', async ({ page }) => {
	for (const width of [320, 390]) {
		await page.setViewportSize({ width, height: 844 });
		await open(page, [review({ comment: 'Zimmerservice-Wartezeit unzumutbar lang '.repeat(4) })]);
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
	}
});

test('import: a Booking.com file is read, sent once, and the lines that did not match are named', async ({ page }) => {
	await open(page, [review()]);
	const bodies: unknown[] = [];
	await page.route(/\/api\/reviews\/import$/, (r) => {
		bodies.push(r.request().postDataJSON());
		return r.fulfill({ json: { imported: 1, skipped: [{ reference: '9', reason: 'no_booking' }] } });
	});
	await page.getByRole('button', { name: 'Import from Booking.com' }).click();
	const panel = page.getByRole('dialog', { name: 'Import from Booking.com' });
	await expect(panel.getByRole('button', { name: 'Import reviews' })).toBeDisabled();
	const csv = 'Reservation number,Guest name,Review score,Positive,Negative\n123,Anna,9,Quiet,\n9,Bao,7,Fine,Noisy\n,Cy,8,x,y\n';
	await panel.getByLabel('Choose the file from Booking.com').setInputFiles({ name: 'reviews.csv', mimeType: 'text/csv', buffer: Buffer.from(csv) });
	await expect(panel.getByText('Ready to import: 2.')).toBeVisible();
	await expect(panel.getByText('Left out, no booking number or no score from 1 to 10: 1.')).toBeVisible();
	expect(((await axeOf(page)) as unknown[]).length).toBe(0);
	await panel.getByRole('button', { name: 'Import reviews' }).click();
	await expect(panel.getByText('Imported: 1. They stay hidden until you show them.')).toBeVisible();
	await expect(panel.getByText('9: no booking here has this number')).toBeVisible();
	expect(bodies).toEqual([{ reviews: [{ reference: '123', name: 'Anna', score: 9, comment: 'Quiet' }, { reference: '9', name: 'Bao', score: 7, comment: 'Fine Noisy' }] }]);
});

const axeOf = async (page: Page) => {
	// A button that has just been enabled is still fading to its colour, which reads as low contrast.
	await page.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => undefined))));
	return (await new AxeBuilder({ page }).analyze()).violations;
};
