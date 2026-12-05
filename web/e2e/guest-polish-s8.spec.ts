import { expect, test } from '@playwright/test';

const room = '/book/main-hotel?preview=1';

for (const width of [320, 390]) {
	test.describe(`guest polish at ${width}px`, () => {
		test.use({ viewport: { width, height: 844 } });

		test('a room with no photo does not fill the screen in modern', async ({ page }) => {
			await page.goto(`${room}&theme=modern`);
			const band = page.locator('[data-part="room"]').first();
			await expect(band).toBeVisible();
			expect((await band.boundingBox())!.height).toBeLessThan(844);
			await expect(band.locator('.photo')).toHaveCount(0);
		});

		test('retreat room with no photo has no empty arch', async ({ page }) => {
			await page.goto(`${room}&theme=retreat`);
			await expect(page.locator('[data-part="room"]').first()).toBeVisible();
			await expect(page.locator('[data-part="room"] .arch')).toHaveCount(0);
		});

		test('retreat payment choices stack in one column', async ({ page }) => {
			await page.goto(`${room}&theme=retreat`);
			await page.locator('[data-part="rate"]').getByRole('button').first().click();
			const kinds = page.locator('[data-part="form"] fieldset:has(input[name="kind"]) .choice');
			await expect(kinds).toHaveCount(2);
			const [a, b] = [await kinds.nth(0).boundingBox(), await kinds.nth(1).boundingBox()];
			expect(Math.abs(a!.x - b!.x)).toBeLessThan(2);
			expect(b!.y).toBeGreaterThan(a!.y + a!.height - 2);
		});

		test('the details step has no empty footer', async ({ page }) => {
			await page.goto(`${room}&theme=classic`);
			await page.locator('[data-part="rate"]').getByRole('button').first().click();
			await expect(page.locator('footer.legal:empty, footer.legal p.small:empty')).toHaveCount(0);
		});

		test('the policy page link is a 44 px target and not browser blue', async ({ page }) => {
			await page.goto(`/book/main-hotel/privacy?preview=1&theme=classic`);
			const link = page.locator('main a:not(.skip)').first();
			await expect(link).toBeVisible();
			expect((await link.boundingBox())!.height).toBeGreaterThanOrEqual(44);
			expect(await link.evaluate((e) => getComputedStyle(e).color)).not.toBe('rgb(0, 0, 238)');
		});
	});
}
