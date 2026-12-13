import { expect, test, type Browser, type Page } from '@playwright/test';

test.skip(process.env.HOTEL_DEMO !== '1', 'needs the demo hotel (HOTEL_DEMO=1), which has cleaning tasks');

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

// The manager gives the first task on the board to Tuan, so he has "Yours" to look at.
async function giveFirstTaskToTuan(browser: Browser, baseURL: string | undefined) {
	const ctx = await browser.newContext({ viewport: { width: 1280, height: 800 }, baseURL });
	const page = await ctx.newPage();
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/rooms');
	const pick = page.getByLabel('Assigned to').first();
	await expect(pick).toBeVisible();
	await pick.selectOption({ label: 'Tuan Le' });
	await expect(page.getByText('Room given.')).toBeVisible();
	await ctx.close();
}

async function facts(page: Page) {
	return page.evaluate(() => {
		const buttons = [...document.querySelectorAll<HTMLElement>('main button, main a.button')].filter((b) => b.offsetParent);
		// the phone shows cards, the tablet and desk a table
		const rows = [...document.querySelectorAll<HTMLElement>('main tbody tr, main .cards .card')].filter((r) => r.offsetParent);
		return {
			sideways: document.documentElement.scrollWidth > document.documentElement.clientWidth,
			short: buttons.filter((b) => b.getBoundingClientRect().height < 43.5).map((b) => b.textContent?.trim()),
			// an icon button keeps its name in a hidden span, which is not drawn but widens scrollWidth
			cut: buttons.filter((b) => b.scrollWidth > b.clientWidth && !b.querySelector('.visually-hidden')).map((b) => b.textContent?.trim()),
			filled: [...document.querySelectorAll<HTMLElement>('main tbody button.primary, main .cards button.primary')].filter((b) => b.offsetParent).length, // a row keeps a desk and a phone copy of its button, and 390 shows cards
			firstHeading: [...document.querySelectorAll<HTMLElement>('main h2')].find((h) => h.offsetParent)?.textContent?.trim(),
			firstRow: (rows[0]?.closest('section') ?? rows[0])?.textContent ?? '',
			// per row: do the buttons either stack at one left edge or share one line?
			stacks: rows.map((r) => {
				const xs = [...r.querySelectorAll<HTMLElement>('.button')].map((b) => b.getBoundingClientRect());
				const lines = new Set(xs.map((b) => Math.round(b.top))).size;
				return xs.length < 2 || lines === 1 || (new Set(xs.map((b) => Math.round(b.left))).size === 1 && lines === xs.length);
			}),
			edges: (() => {
				const h = [...document.querySelectorAll<HTMLElement>('main h2')].find((h) => h.offsetParent)?.getBoundingClientRect().left ?? 0;
				const c = rows[0]?.getBoundingClientRect().left ?? 0;
				return [Math.round(h), Math.round(c)];
			})()
		};
	});
}

for (const width of [390, 744]) {
	test(`housekeeping at ${width}: Yours first, 44px targets, nothing cut, no sideways scroll`, async ({ page, browser, baseURL }) => {
		test.setTimeout(120_000);
		await giveFirstTaskToTuan(browser, baseURL);
		await page.setViewportSize({ width, height: 900 });
		await loginAs(page, 'tuan@hotel.com');
		await page.goto('/rooms');
		await expect(page.getByRole('heading', { name: /^Yours \(\d+\)$/ })).toBeVisible();
		const f = await facts(page);
		expect(f.sideways, 'scrolls sideways').toBe(false);
		expect(f.short, 'targets under 44px').toEqual([]);
		expect(f.cut, 'cut labels').toEqual([]);
		expect(f.firstHeading).toMatch(/^Yours/);
		expect(f.firstRow).toContain('Yours');
		expect(f.filled, 'one filled button').toBe(1);
		if (width < 640) {
			expect(f.stacks.every(Boolean), 'buttons stack or share one line').toBe(true);
			expect(f.edges[0], 'heading and rows share the left edge').toBe(f.edges[1]);
		}
	});
}

test('manager at 1280: Rooms fits, no filled row button', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 800 });
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/rooms');
	await expect(page.getByRole('heading', { name: 'Cleaning today' })).toBeVisible();
	const f = await facts(page);
	expect(f.sideways).toBe(false);
	expect(f.cut).toEqual([]);
	expect(f.filled, 'the header has the one filled button').toBe(0);
});
