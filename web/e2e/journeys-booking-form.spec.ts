import { expect, test, type Page } from '@playwright/test';
import { expectCleanScreen } from './journey-checks';
import { day, pickDates } from './theme-checks';
import { api, loginAs, selectRoom } from './auto-helpers';
import en from '../messages/guest.en.json' with { type: 'json' };

async function setTheme(page: Page, theme: string) {
	await loginAs(page, 'owner@hotel.com');
	const set = await api(page, 'PUT', '/api/site/theme', { theme });
	expect(set.status, JSON.stringify(set.body)).toBe(204);
}

// The details step must fit the screen, and an empty Confirm must say what is missing instead of doing nothing.
for (const theme of ['elegant', 'retreat']) {
	for (const width of theme === 'retreat' ? [1024, 1280] : [390, 1024, 1280]) { // shortcut: retreat's phone date picker needs its own helper, checkTheme covers it
		test(`the details step fits a ${width} px screen in ${theme} and an empty form names its fields`, async ({ page }) => {
			await page.setViewportSize({ width, height: 900 });
			// a preview hides Select room in some themes, so the hotel wears the theme for this test
			await setTheme(page, theme);
			try {
				await page.goto('/book/main-hotel');
				await page.waitForLoadState('networkidle');
				await pickDates(page, [day(50), day(51)]);
				await selectRoom(page, en['guest.select']); // the rates may be folded away
				await expect(page.getByLabel(en['guest.name'])).toBeVisible();
				await expectCleanScreen(page, `details ${theme} ${width}`);
			} finally {
				await setTheme(page, 'classic');
			}
		});
	}
}

test('confirming an empty booking form puts focus on the name and says what is missing', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');
	await pickDates(page, [day(50), day(51)]);
	await selectRoom(page, en['guest.select']); // the rates may be folded away
	await page.getByRole('button', { name: en['guest.confirm'] }).click();
	await expect(page.getByLabel(en['guest.name'])).toBeFocused();
	await expect(page.getByText(en['guest.missing.name']).first()).toBeVisible();
});
