import { expect, test, type Page } from '@playwright/test';
import { api, personPage } from './auto-helpers.ts';
import { expectCleanScreen, roomToClean } from './journey-checks.ts';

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
		expect(await card.locator('.foot .button.primary').count(), 'at most one filled button').toBeLessThanOrEqual(1);
		expect(Math.abs(a.width - b.width), 'equal widths').toBeLessThanOrEqual(1);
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
		const submit = footer.locator('button[type=submit]').last(); // passing sits on the far side
		const sb = await box(submit);
		expect(sb.height, 'label on one line').toBeLessThanOrEqual(48);
		expect(390 - (sb.x + sb.width), 'margin to the right edge').toBeGreaterThanOrEqual(8);
		expect(await submit.getAttribute('class'), 'the sheet has one filled button, and it is passing').toContain('primary');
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
		await expect(page.getByRole('heading', { name: /^Meals( today| tomorrow)?$/, level: 1 })).toBeVisible();
		await page.getByRole('button', { name: 'Next day' }).click();
		// late in the evening the page opens on tomorrow, so one step on is either tomorrow or the day after
		await expect(page.getByRole('heading', { name: /^Meals( tomorrow)?$/, level: 1 })).toBeVisible();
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

test('rooms at 744: the table has an action column and one header row for all sections', async ({ browser, baseURL }) => {
	const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width: 744, height: 900 });
	const tuan = await personPage(browser, baseURL, 'tuan@hotel.com', { width: 744, height: 900 });
	const page = tuan.page;
	try {
		await roomToClean(mai.page, 'Tablet Guest', 0);
		const second = await roomToClean(mai.page, 'Tablet Guest Two', 1);
		expect((await api(mai.page, 'PATCH', `/api/rooms/${second.id}/status`, { status: 'inspect' })).status).toBe(204);
		const rooms = (await api<{ id: string; status: string }[]>(mai.page, 'GET', '/api/rooms')).body;
		const clean = rooms.filter((r) => r.status === 'clean').slice(0, 2);
		for (const r of clean) await api(mai.page, 'PATCH', `/api/rooms/${r.id}/status`, { status: 'dirty' });
		await page.goto('/rooms');
		await expect(page.getByRole('button', { name: 'Start' }).first()).toBeVisible();
		await page.waitForLoadState('networkidle');
		await shot(page, 'rooms', 744);
		expect(await page.locator('thead').evaluateAll((h) => h.filter((e) => e.getBoundingClientRect().height > 2).length), 'one visible header row').toBeLessThanOrEqual(1);
		expect(await page.getByRole('columnheader', { name: 'Room', exact: true }).count(), 'every table keeps its header for screen readers').toBeGreaterThanOrEqual(2);
		await expectCleanScreen(page, 'rooms 744');
		const folds = page.locator('details.fold');
		const pitch = (await box(folds.nth(1))).y - (await box(folds.nth(0))).y;
		expect(pitch, 'floor fold rows sit close together').toBeLessThanOrEqual(52);
		const main = page.locator('.wide td .button:visible:not(.menu .button)');
		expect(await page.locator('.wide td .button.primary:visible').count(), 'one filled button in the list').toBe(1);
		const widths = new Set<number>();
		for (const b of await main.all()) widths.add(Math.round((await box(b)).width));
		expect([...widths], 'all action buttons are as wide as one another').toHaveLength(1);
		const start = await box(page.getByRole('button', { name: 'Start' }).first());
		expect(start.width).toBeGreaterThan(0);
	} finally {
		await mai.ctx.close();
		await tuan.ctx.close();
	}
});

test('dishes at 390: the allergens line sits 4 px under the name', async ({ browser, baseURL }) => {
	const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width: 390, height: 900 });
	const page = mai.page;
	try {
		await api(page, 'POST', '/api/meals/dishes', { name: 'Gap dish', allergensRecorded: true, allergens: ['milk'] });
		await page.goto('/meals/dishes');
		const row = page.locator('tbody tr', { hasText: 'Gap dish' });
		await expect(row).toBeVisible();
		await page.waitForLoadState('networkidle');
		const name = await box(row.locator('button.open'));
		const line = await row.locator('td[data-priority="detail"]').evaluate((e) => {
			const r = document.createRange();
			r.selectNodeContents(e);
			return r.getBoundingClientRect().top;
		});
		expect(line - (name.y + name.height), 'gap between name and allergens').toBeLessThanOrEqual(4);
		await shot(page, 'dishes-gap', 390);
	} finally {
		await mai.ctx.close();
	}
});

for (const width of [390, 744]) {
	test(`plans page at ${width}: buttons are real buttons and nothing is off`, async ({ browser, baseURL }) => {
		const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width, height: 900 });
		try {
			await mai.page.goto('/prices/plans');
			await expect(mai.page.getByRole('link', { name: /Set rates/ }).first()).toBeVisible();
			await mai.page.waitForLoadState('networkidle');
			await shot(mai.page, 'plans', width);
			for (const b of await mai.page.getByRole('link', { name: /Set rates|Edit/ }).all()) expect(await b.getAttribute('class')).toContain('secondary');
			await expectCleanScreen(mai.page, `plans ${width}`);
		} finally {
			await mai.ctx.close();
		}
	});
}

test('housekeeping room row at 744: both buttons keep their words inside', async ({ browser, baseURL }) => {
	const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width: 744, height: 900 });
	try {
		await inspectRoom(mai.page);
		await expect(mai.page.locator('.actions button:visible').nth(1)).toBeVisible();
		await mai.page.waitForLoadState('networkidle');
		const cut = await mai.page.locator('.actions button').evaluateAll((els) => (els as HTMLElement[]).filter((e) => e.offsetParent && e.scrollWidth > e.clientWidth + 1).map((e) => `${e.textContent} ${e.scrollWidth} in ${e.clientWidth}`));
		expect(cut).toEqual([]);
	} finally {
		await mai.ctx.close();
	}
});
