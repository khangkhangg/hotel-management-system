import { expect, test, type Page } from '@playwright/test';

// Needs the demo hotel: run with E2E_DEMO=1. Manager screens must fit a 320 px phone without sideways scroll.
test.skip(process.env.E2E_DEMO !== '1', 'needs the demo hotel (E2E_DEMO=1)');
test.use({ viewport: { width: 320, height: 700 } });

const asManager = async (page: Page) => {
	await page.goto('/sign-in');
	await page.getByRole('button', { name: 'Try the demo' }).click();
	await page.getByRole('button', { name: 'Try as Manager' }).click();
	await expect(page.locator('nav.bottom')).toBeVisible();
};

for (const path of ['/team/schedule', '/issues']) {
	test(`${path} fits 320 px`, async ({ page }) => {
		await asManager(page);
		await page.goto(path);
		await expect(page.locator('main h1, main h2').first()).toBeVisible();
		await page.waitForLoadState('networkidle');
		// Rows and the week strip are boxes that may scroll their own content, but they must end inside the screen.
		const out = await page.evaluate(() => [...document.querySelectorAll<HTMLElement>('main tbody tr, main .strip')].filter((e) => e.getBoundingClientRect().right > innerWidth + 1).map((e) => `${e.tagName.toLowerCase()}.${e.className}`));
		expect(await page.locator('.strip, main table, main .cards').count(), 'screen has content').toBeGreaterThan(0);
		expect(out).toEqual([]);
	});
}
