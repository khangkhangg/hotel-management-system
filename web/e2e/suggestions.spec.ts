import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

// A page that is still fading in fails the contrast check, so the pages do not animate.
test.use({ reducedMotion: 'reduce' });

// The suggestion goes in through the test route; the page and the API do everything else.
const seed = async (page: Page, title: string, effect: number, risk: 'safe' | 'check') => {
	const limit = risk === 'check' ? '&limit=' + encodeURIComponent('Above ceiling 3.00m') : '';
	const res = await page.request.get(`/api/test/suggestion?title=${encodeURIComponent(title)}&effect=${effect}&risk=${risk}&from=185000&to=205000${limit}`);
	expect(res.ok()).toBe(true);
};

test('a manager applies one price, the safe ones together, and undoes the batch', async ({ page }) => {
	await page.request.get('/api/test/login?email=daniel@hotel.com');
	const stamp = Date.now().toString(36);
	const [big, small, risky, last] = [`Raise big ${stamp}`, `Raise small ${stamp}`, `Raise risky ${stamp}`, `Raise last ${stamp}`];
	await seed(page, big, 90000, 'safe');
	await seed(page, small, 5000, 'safe');
	await seed(page, risky, 7000, 'check');
	await seed(page, last, 1000, 'safe');
	const row = (title: string) => page.getByRole('button', { name: new RegExp(`^${title}`) });

	await page.goto('/prices/suggestions');
	await expect(page.getByRole('heading', { name: /^Suggestions/, level: 1 })).toBeVisible();
	await expect(page.getByRole('heading', { name: /^Inside your limits/ })).toBeVisible();
	await expect(page.getByRole('heading', { name: /^Needs a person/ })).toBeVisible();
	await expect(page.getByRole('button', { name: /^Apply \d+ safe changes/ })).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

	// The reasons open in a side panel, and the panel closes with Escape.
	await row(risky).click();
	const panel = page.getByRole('dialog', { name: risky });
	await expect(panel.getByText('Occupancy')).toBeVisible();
	await expect(panel.getByText('92 percent')).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(panel).toBeHidden();

	// Selecting rows gives a bar with the effect of exactly those rows.
	await page.getByLabel(`Select ${big}`).check();
	await expect(page.getByRole('status').filter({ hasText: '1 selected:' })).toBeVisible();
	await page.getByLabel(`Select ${big}`).uncheck();

	// One apply takes the row off the list and says so.
	await page.getByRole('button', { name: `Apply ${big}` }).click();
	await expect(page.getByRole('status').filter({ hasText: 'Price applied' })).toBeVisible();
	await expect(row(big)).toHaveCount(0);

	// The batch takes only the safe ones. The risky one stays.
	await page.getByRole('button', { name: /^Apply \d+ safe changes/ }).click();
	await expect(page.getByRole('status').filter({ hasText: /prices applied/ })).toBeVisible();
	await expect(row(small)).toHaveCount(0);
	await expect(row(risky)).toBeVisible();

	// Undo puts the prices back. An undone suggestion leaves the list.
	await page.getByRole('button', { name: 'Undo' }).last().click();
	await expect(page.getByRole('status').filter({ hasText: 'Price put back.' })).toBeVisible();
	await expect(row(risky)).toBeVisible();
});

test('the page has no sideways scroll on a tablet or a phone, and passes the accessibility check', async ({ page }) => {
	await page.request.get('/api/test/login?email=daniel@hotel.com');
	await seed(page, `Width check ${Date.now().toString(36)}`, 5000, 'safe');
	for (const width of [375, 744]) {
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/prices/suggestions');
		await expect(page.getByRole('heading', { name: /^Suggestions/, level: 1 })).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
		expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	}
});

test('the old Approvals address lands on Suggestions, and the limits screen still opens', async ({ page }) => {
	await page.request.get('/api/test/login?email=daniel@hotel.com');
	await page.goto('/prices/approvals');
	await expect(page).toHaveURL(/\/prices\/suggestions$/);
	await page.goto('/prices/suggestions/limits');
	await expect(page.getByRole('heading', { name: 'Limits and rival prices', level: 1 })).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});

test('the page says what belongs here when nothing waits', async ({ page }) => {
	await page.request.get('/api/test/login?email=daniel@hotel.com');
	await page.route('**/api/suggestions', (route) => route.fulfill({ json: [] }));
	await page.goto('/prices/suggestions');
	await expect(page.getByText('New ones appear each morning')).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});
