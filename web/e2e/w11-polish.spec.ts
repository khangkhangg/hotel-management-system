import { expect, test, type Page } from '@playwright/test';

// Needs the demo hotel: run with E2E_DEMO=1.
test.skip(process.env.E2E_DEMO !== '1', 'needs demo hotel (E2E_DEMO=1)');

const as = async (page: Page, role: string) => {
	await page.goto('/sign-in');
	await page.getByRole('button', { name: 'Try the demo' }).click();
	await page.getByRole('button', { name: `Try as ${role}` }).click();
	await expect(page).not.toHaveURL(/sign-in/);
};

test.describe('guest elegant', () => {
	test.use({ viewport: { width: 390, height: 844 } });
	test('Show rooms lands the rooms list under the top of the page', async ({ page }) => {
		await page.goto('/book/main-hotel?preview=1&theme=elegant');
		await page.waitForLoadState('networkidle'); // the page is drawn on the server first; wait for the click handlers
		await page.getByRole('button', { name: 'Show rooms' }).first().click();
		const top = () => page.evaluate(() => document.getElementById('rooms')!.getBoundingClientRect().top);
		await expect.poll(top, { timeout: 5000 }).toBeLessThan(120);
		expect(await top()).toBeGreaterThanOrEqual(0);
	});
});

for (const width of [320, 390]) {
	test.describe(`staff at ${width}px`, () => {
		test.use({ viewport: { width, height: 700 } });
		test(`the top bar fits and service requests line up`, async ({ page }) => {
			await as(page, 'Front desk');
			await page.goto('/inbox/services');
			await expect(page.getByRole('heading', { name: 'Service requests' })).toBeVisible();
			await page.waitForLoadState('networkidle');
			const wide = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
			expect(wide).toBeLessThanOrEqual(0);
			for (const row of await page.locator('.item .row').all()) {
				const heights = await row.getByRole('button').evaluateAll((bs) => bs.map((b) => Math.round(b.getBoundingClientRect().height)));
				expect(new Set(heights).size).toBe(1);
			}
			await expect(page.locator('main')).not.toContainText(/\b1 people\b|\d{4}-\d\d-\d\d \d\d:\d\d/);
		});
	});
}

test('the extras dialog checkboxes have a 44 px label', async ({ page }) => {
	await as(page, 'Owner');
	await page.goto('/extras');
	await page.getByRole('button', { name: 'Add extra' }).click();
	const label = page.getByRole('dialog').locator('.check label').first();
	await expect(label).toBeVisible();
	expect((await label.boundingBox())!.height).toBeGreaterThanOrEqual(44);
});
