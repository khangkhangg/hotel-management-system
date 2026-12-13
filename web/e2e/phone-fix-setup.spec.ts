import { expect, test, type Locator, type Page } from '@playwright/test';

// Phone (390px) layout of the setup, price and daily screens. Needs the demo hotel.
test.skip(process.env.HOTEL_DEMO !== '1', 'needs the demo hotel (HOTEL_DEMO=1)');
test.use({ viewport: { width: 390, height: 844 } });

async function open(page: Page, path: string) {
	expect((await page.request.get('/api/test/login?email=owner%40hotel.com')).status()).toBe(204);
	await page.goto(path);
	await page.waitForLoadState('networkidle');
}
const box = async (l: Locator) => (await l.boundingBox())!;
const middle = async (l: Locator) => {
	const b = await box(l);
	return b.y + b.height / 2;
};
const border = (l: Locator) => l.evaluate((e) => getComputedStyle(e).borderTopWidth);

const feed = (page: Page, path: string, json: unknown) => page.route('**/api/' + path, (r) => (r.request().method() === 'GET' ? r.fulfill({ json }) : r.fallback()));

test('checklist rows read title and badge, then full-width text, then button', async ({ page }) => {
	await open(page, '/setup');
	const row = page.locator('main ul.rows li:not(.done)').first();
	const name = row.locator('.name');
	const note = row.locator('.what .muted').first();
	const width = (await box(row)).width;
	expect(Math.abs((await middle(name)) - (await middle(row.locator('.badge'))))).toBeLessThan(14);
	expect((await box(note)).width).toBeGreaterThan(width * 0.85);
	const button = await box(row.locator('a.button'));
	expect(button.y).toBeGreaterThan((await box(note)).y + (await box(note)).height);
	expect(button.width).toBeGreaterThan(width * 0.85);
});

test('channel steps 2 to 4 are one card that says why a step is off', async ({ page }) => {
	await feed(page, 'channel', { connection: null, maps: [] });
	await open(page, '/setup/channels');
	const list = page.getByRole('list', { name: 'Connection steps' });
	expect(await border(list)).toBe('1px');
	const third = list.getByRole('listitem').nth(1);
	await expect(third.getByRole('button')).toBeDisabled();
	await expect(third.getByText('Save the connection in step 2 first.')).toBeVisible();
});

test('staff rows are two lines with the menu at the right, and no "No pay"', async ({ page }) => {
	await open(page, '/setup/staff');
	const row = page.getByRole('row').filter({ hasText: 'Bao Tran' });
	await expect(row.getByText('No pay')).toBeHidden();
	const r = await box(row);
	expect(r.height).toBeLessThan(80);
	const menu = await box(row.getByRole('button', { name: 'Actions' }));
	expect(menu.x + menu.width).toBeGreaterThan(r.x + r.width - 20);
});

test('activity search is full width with the two filters side by side under it', async ({ page }) => {
	await open(page, '/setup/activity');
	const search = await box(page.getByRole('searchbox'));
	expect(search.width).toBeGreaterThan(340);
	const person = await box(page.getByLabel('Staff member'));
	const show = await box(page.getByLabel('Show', { exact: true }));
	expect(person.y).toBeGreaterThan(search.y + search.height);
	expect(Math.abs(person.y - show.y)).toBeLessThan(2);
});

test('a disabled save says why and fills the card', async ({ page }) => {
	await feed(page, 'rules', { country: '', vatPercent: 8, packs: [] });
	await feed(page, 'rules/requests', []);
	await open(page, '/setup/rules');
	const save = page.getByRole('button', { name: 'Save rules' });
	await expect(save).toBeDisabled();
	await expect(save).toHaveAccessibleDescription('Choose a country');
	expect((await box(save)).width).toBeGreaterThan(300);
	await expect(page.getByRole('heading', { name: 'Asks for changes' })).toHaveCount(0);
	await page.goto('/setup/invoicing');
	const connection = page.getByRole('button', { name: 'Save connection' });
	await expect(connection).toBeVisible();
	expect((await box(connection)).width).toBeGreaterThan(300);
});

test('price arrows sit level with the heading, folded weeks are even, suggestions button is wide', async ({ page }) => {
	await open(page, '/prices');
	const heading = page.getByRole('heading', { level: 2, name: /next \d+ nights/ });
	expect(Math.abs((await middle(heading)) - (await middle(page.getByRole('button', { name: /^Previous/ }))))).toBeLessThan(6);
	expect((await box(page.getByRole('link', { name: /suggested price|price suggestion/i }))).width).toBeGreaterThan(300);
	const tops = [];
	for (const s of (await page.locator('details.week:not([open]) summary').all()).slice(0, 3)) tops.push((await box(s)).y);
	expect(tops[1] - tops[0]).toBeLessThan(52);
	expect(Math.abs(tops[2] - tops[1] - (tops[1] - tops[0]))).toBeLessThan(2);
});

test('every rate plan row has one action', async ({ page }) => {
	await open(page, '/prices/plans');
	const rows = page.locator('main tbody tr');
	await expect(rows.first()).toBeVisible();
	for (const row of await rows.all()) await expect(row.getByRole('link')).toBeVisible();
});

test('promo estimate sits under its title, and gain shares the row with Edit', async ({ page }) => {
	await open(page, '/prices/promo-codes');
	const suggestion = page.getByRole('table', { name: /Suggest/ }).getByRole('row').nth(1);
	const title = await box(suggestion.locator('strong'));
	const estimate = await box(suggestion.getByText('(estimate)'));
	expect(Math.abs(estimate.x - title.x)).toBeLessThan(2);
	expect(estimate.y).toBeGreaterThan(title.y + title.height - 2);
	const row = page.getByRole('row').filter({ hasText: 'WELCOME' });
	expect(Math.abs((await middle(row.getByText('Gain'))) - (await middle(row.getByRole('button', { name: /^Edit/ }))))).toBeLessThan(10);
});

test('rooms blocks keep their heading inside one card', async ({ page }) => {
	await open(page, '/rooms');
	for (const name of [/^Cleaning today/, /^Other rooms/, /^Room types/]) {
		const block = page.locator('main section.block').filter({ has: page.getByRole('heading', { name }) });
		expect(await border(block)).toBe('1px');
	}
});

test('extras lead, with one filled button, no nested box and no zero sentence', async ({ page }) => {
	await open(page, '/extras');
	await expect(page.getByRole('heading', { name: /^Extras \(/ })).toBeVisible();
	await expect(page.locator('main .button.primary:visible')).toHaveCount(1);
	const extras = await box(page.getByRole('heading', { name: /^Extras \(/ }));
	expect(extras.y).toBeLessThan((await box(page.getByRole('heading', { name: /^Packages \(/ }))).y);
	await expect(page.locator('main')).not.toContainText('(0%)');
	for (const inner of await page.locator('main section .empty .empty, main section .wrap').all()) expect(await border(inner)).toBe('0px');
});

test('a lost item shows its status beside the name and a wide button', async ({ page }) => {
	await feed(page, 'lost-items', [{ id: 'l1', description: 'Black umbrella', location: '', foundIn: 'Room 105', foundOn: '2026-12-01', status: 'stored', ownerName: '', keepUntil: '2027-03-01' }]);
	await open(page, '/lost-and-found');
	const row = page.locator('main tbody tr').first();
	expect(Math.abs((await middle(row.locator('strong'))) - (await middle(row.locator('.badge'))))).toBeLessThan(12);
	expect((await box(row.getByRole('button', { name: 'Hand over' }))).width).toBeGreaterThan((await box(row)).width * 0.85);
});

test('a review reply opens from a button', async ({ page }) => {
	await open(page, '/reviews');
	const card = page.locator('main ul.items li').first();
	await expect(card.getByRole('textbox')).toBeHidden();
	await card.getByRole('button', { name: 'Reply', exact: true }).click();
	await expect(card.getByRole('textbox')).toBeVisible();
});

test('the risk queue is short when empty and each likely booking opens from a button', async ({ page }) => {
	await open(page, '/risk');
	await expect(page.getByRole('heading', { name: 'Nothing to review' })).toHaveCount(0);
	await expect(page.getByText('Nothing is waiting for review.')).toBeVisible();
	await expect(page.getByText(/No phone number: open the booking/)).toHaveCount(1);
	const rows = page.locator('main ul.likely li');
	await expect(rows.first().getByRole('button', { name: /^Open booking/ })).toBeVisible();
	expect(await border(rows.nth(1))).toBe('1px');
});

test('the kiosk keeps a space before the dot', async ({ page }) => {
	await open(page, '/kiosk');
	await expect(page.locator('main')).toContainText('Bao Tran ·');
});

for (const locale of ['en', 'vi', 'es', 'pt', 'zh-Hans']) {
	test(`no sideways scroll in ${locale}`, async ({ page }) => {
		test.setTimeout(120_000);
		await page.addInitScript((l) => localStorage.setItem('staffLocale', l), locale);
		const wide: string[] = [];
		await open(page, '/setup');
		for (const path of ['setup', 'setup/channels', 'setup/staff', 'setup/activity', 'setup/rules', 'setup/invoicing', 'prices', 'prices/plans', 'prices/promo-codes', 'rooms', 'extras', 'lost-and-found', 'reviews', 'risk', 'kiosk']) {
			await page.goto('/' + path);
			await page.waitForLoadState('networkidle');
			if (await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth)) wide.push(path);
		}
		expect(wide).toEqual([]);
	});
}
