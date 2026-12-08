import { expect, test } from '@playwright/test';
import { pickStay, selectRoom } from './auto-helpers.ts';

const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);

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
			// A Retreat preview hides the Select room buttons on purpose (bookings are off), so no user click can reach the details step here; the dates are already set.
			// Fire the hidden button's own click, because the form is what this test measures.
			await page.locator('[data-part="rate"] button').first().dispatchEvent('click');
			const kinds = page.locator('[data-part="form"] fieldset:has(input[name="kind"]) .choice');
			await expect(kinds).toHaveCount(2);
			const [a, b] = [await kinds.nth(0).boundingBox(), await kinds.nth(1).boundingBox()];
			expect(Math.abs(a!.x - b!.x)).toBeLessThan(2);
			expect(b!.y).toBeGreaterThan(a!.y + a!.height - 2);
		});

		test('the details step has no empty footer', async ({ page }) => {
			await page.goto('/book/main-hotel?theme=classic');
			await page.waitForLoadState('networkidle'); // the page is drawn on the server first
			await pickStay(page, day(20), day(22));
			await selectRoom(page);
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

test.describe('no-cover heroes, tech language select and manage loading', () => {
	test.use({ viewport: { width: 390, height: 844 } });

	for (const theme of ['retreat', 'busy']) {
		test(`${theme} with no cover photo has a short hero`, async ({ page }) => {
			await page.goto(`${room}&theme=${theme}`);
			const hero = page.locator('.cover, .hero, .mosaic').first();
			await expect(hero).toBeVisible();
			// Another spec may have given the shared hotel a cover photo; this check is for hotels without one.
			test.skip((await hero.locator('img').count()) > 0, 'the hotel has a cover photo');
			expect((await hero.boundingBox())!.height).toBeLessThan(420);
		});
	}

	test('tech header shows the whole language name in Vietnamese', async ({ page }) => {
		await page.goto(`${room}&theme=tech&lang=vi`);
		const select = page.locator('[data-part="header"] select');
		await expect(select).toBeVisible();
		expect(await select.evaluate((e) => e.scrollWidth <= e.clientWidth + 1)).toBe(true);
	});

	test('manage shows a loading line, not a blank card, while the booking loads', async ({ page }) => {
		await page.route('**/api/manage/**', async (r) => {
			if (r.request().url().includes('bills')) return r.continue();
			await new Promise((f) => setTimeout(f, 1500));
			await r.continue();
		});
		await page.goto('/book/main-hotel/manage?token=slow.token');
		await expect(page.locator('[role="status"][aria-busy="true"] p')).toBeVisible();
	});
});

test('the Show rooms button spans the whole date form on a phone', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');
	await page.getByRole('button', { name: /Change$/ }).click();
	const dialog = page.locator('main');
	const button = page.locator('dialog button[type="submit"]');
	const [b, f] = [await button.boundingBox(), await page.locator('dialog form').boundingBox()];
	expect(b!.width).toBeGreaterThan(f!.width - 4);
});
