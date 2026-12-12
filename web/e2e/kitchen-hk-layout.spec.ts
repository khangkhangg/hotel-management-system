import { expect, test, type Page } from '@playwright/test';
import { api, personPage } from './auto-helpers.ts';
import { roomToClean } from './journey-checks.ts';

// Layout of the kitchen dishes list, the housekeeping room card and the inspection sheet on a phone and a tablet.
// SHOT_DIR and SHOT_TAG (before/after) save a picture of each screen.
const shot = (page: Page, name: string, width: number) => process.env.SHOT_DIR && page.screenshot({ path: `${process.env.SHOT_DIR}/${name}-${process.env.SHOT_TAG ?? 'now'}-${width}.png` });
const box = async (l: ReturnType<Page['locator']>) => (await l.boundingBox())!;

// A full-screen dim layer outside an open dialog is a scrim that greys the whole screen.
async function strayScrims(page: Page) {
	return page.evaluate(() =>
		[...document.querySelectorAll<HTMLElement>('body *')]
			.filter((e) => {
				const s = getComputedStyle(e);
				const r = e.getBoundingClientRect();
				const dim = s.backgroundColor !== 'rgba(0, 0, 0, 0)' && s.display !== 'none' && s.visibility !== 'hidden';
				return dim && ['fixed', 'absolute'].includes(s.position) && r.width >= innerWidth * 0.9 && r.height >= innerHeight * 0.9 && !e.closest('dialog');
			})
			.map((e) => `${e.tagName}.${e.className}`),
	);
}

for (const width of [390, 744]) {
	test(`kitchen dishes list at ${width}: one card, compact rows, search starts at the title`, async ({ browser, baseURL }) => {
		const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width, height: 900 });
		const page = mai.page;
		try {
			for (const [name, allergens] of [['Chicken rice', []], ['Eggs and bread', ['eggs', 'gluten', 'milk']], ['Fruit and yoghurt', ['milk', 'peanuts']], ['Grilled sea bass', ['fish', 'milk']], ['Pho', []]] as [string, string[]][])
				await api(page, 'POST', '/api/meals/dishes', { name, allergensRecorded: true, allergens });
			await page.goto('/meals/dishes');
			const title = page.getByRole('heading', { name: /\d+ dishes/ });
			await expect(title).toBeVisible();
			await shot(page, 'dishes', width);
			const search = page.getByRole('searchbox', { name: 'Search dishes' });
			const t = await box(title);
			const s = await box(search);
			if (s.y >= t.y + t.height - 1) expect(Math.abs(s.x - t.x), 'search starts at the title edge').toBeLessThanOrEqual(1);
			if (width === 390) expect(s.width, 'search is full width').toBeGreaterThanOrEqual(300);
			expect(await page.locator('div[data-flush="true"]').count(), 'the table sits in the section, not in its own card').toBe(1);
			const rows = page.locator('tbody tr');
			for (let i = 0; i < (await rows.count()); i++) expect((await box(rows.nth(i))).height, `row ${i} height`).toBeLessThanOrEqual(84);
			expect(await strayScrims(page)).toEqual([]);
		} finally {
			await mai.ctx.close();
		}
	});
}

// A room waiting for inspection that also has a cleaning task shows two buttons on its phone card.
async function inspectRoom(page: Page) {
	const room = await roomToClean(page, 'Layout Guest', 0);
	expect((await api(page, 'PATCH', `/api/rooms/${room.id}/status`, { status: 'inspect' })).status).toBe(204);
	await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
	await page.goto('/rooms');
	return room;
}

test('housekeeping room card at 390: one filled button, the other beside it with a gap', async ({ browser, baseURL }) => {
	const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width: 390, height: 900 });
	const page = mai.page;
	try {
		const room = await inspectRoom(page);
		const card = page.locator('li.card', { hasText: room.number }).first();
		await expect(card).toBeVisible();
		await shot(page, 'hk-card', 390);
		const buttons = card.locator('.foot .button');
		expect(await buttons.count()).toBe(2);
		const a = await box(buttons.nth(0));
		const b = await box(buttons.nth(1));
		expect(Math.abs(a.y - b.y), 'side by side').toBeLessThanOrEqual(1);
		expect(b.x - (a.x + a.width), 'gap between the buttons').toBeGreaterThanOrEqual(8);
		expect(await card.locator('.foot .button.primary').count(), 'one primary action').toBe(1);
		expect(await strayScrims(page)).toEqual([]);
	} finally {
		await mai.ctx.close();
	}
});

test('inspection sheet at 390: one compact row per item, a real Cancel, a label on one line', async ({ browser, baseURL }) => {
	const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width: 390, height: 900 });
	const page = mai.page;
	try {
		const room = await inspectRoom(page);
		await page.locator('li.card', { hasText: room.number }).first().locator('.foot .button').first().click();
		const sheet = page.getByRole('dialog');
		await expect(sheet).toBeVisible();
		await shot(page, 'inspect', 390);
		const rows = sheet.locator('.point');
		expect(await rows.count()).toBe(5);
		for (let i = 0; i < 5; i++) expect((await box(rows.nth(i))).height, `item ${i} height`).toBeLessThanOrEqual(56);
		const footer = sheet.locator('footer');
		const cancel = footer.getByRole('button').first();
		expect(await cancel.getAttribute('class')).toContain('secondary');
		const submit = footer.locator('button[type=submit]');
		const sb = await box(submit);
		expect(sb.height, 'label on one line').toBeLessThanOrEqual(48);
		expect(390 - (sb.x + sb.width), 'margin to the right edge').toBeGreaterThanOrEqual(8);
		expect(await submit.getAttribute('class'), 'sending back is not the main action').not.toContain('primary');
		for (const label of await sheet.locator('.point > .check:first-child input[type=checkbox]').all()) await label.check({ force: true });
		expect(await submit.getAttribute('class'), 'passing is the main action').toContain('primary');
	} finally {
		await mai.ctx.close();
	}
});

test('meals page title follows the chosen day', async ({ browser, baseURL }) => {
	const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width: 390, height: 900 });
	const page = mai.page;
	try {
		await page.goto('/meals');
		await expect(page.getByRole('heading', { name: 'Meals today', level: 1 })).toBeVisible();
		await page.getByRole('button', { name: 'Next day' }).click();
		await expect(page.getByRole('heading', { name: 'Meals', level: 1, exact: true })).toBeVisible();
	} finally {
		await mai.ctx.close();
	}
});

test('a room with an open issue asks before Start and Mark clean, and Mark clean shows a toast', async ({ browser, baseURL }) => {
	const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width: 390, height: 900 });
	const page = mai.page;
	try {
		const room = await roomToClean(page, 'Issue Guest', 0);
		expect((await api(page, 'POST', '/api/maintenance-tickets', { roomId: room.id, description: 'Tap drips' })).status).toBe(201);
		await page.goto('/rooms');
		const card = page.locator('li.card', { hasText: room.number }).first();
		await card.getByRole('button', { name: 'Start' }).click();
		const dialog = page.getByRole('dialog', { name: `Room ${room.number} has an open issue` });
		await expect(dialog).toBeVisible();
		await dialog.getByRole('button', { name: 'Cancel' }).click();
		await expect(card.getByRole('button', { name: 'Start' })).toBeVisible();
		await card.getByRole('button', { name: 'Start' }).click();
		await dialog.getByRole('button', { name: 'Start' }).click();
		await expect(card.getByRole('button', { name: 'Mark clean' })).toBeVisible();
		await card.getByRole('button', { name: 'Mark clean' }).click();
		await dialog.getByRole('button', { name: 'Mark clean' }).click();
		await expect(page.getByText(`Room ${room.number} is marked clean.`)).toBeVisible();
	} finally {
		await mai.ctx.close();
	}
});
