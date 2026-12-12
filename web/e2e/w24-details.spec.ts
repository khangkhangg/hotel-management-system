import { test, expect } from '@playwright/test';
import { day, pickDates } from './theme-checks';
import en from '../messages/guest.en.json' with { type: 'json' };
import type { ThemeName } from '../src/lib/guest/themes/names';

// Renders of the details step at 390 for the design review: set W24_OUT to keep them.
const themes: ThemeName[] = ['elegant', 'simple', 'modern', 'classic', 'busy', 'tech', 'retreat'];
const out = process.env.W24_OUT ?? '';

for (const theme of themes) test(`${theme}: the details step renders`, async ({ page }) => {
	test.skip(!out, 'pictures only');
	test.setTimeout(90_000);
	expect((await page.request.get('/api/test/login?email=owner@hotel.com')).status()).toBe(204);
	const property = (await (await page.request.get('/api/properties')).json())[0].id as string;
	const csrf = (await (await page.request.get('/api/csrf')).json()).token as string;
	const set = async (theme: string) => expect((await page.request.put('/api/site/theme', { data: { theme }, headers: { 'X-CSRF-Token': csrf, 'X-Property-Id': property } })).status()).toBe(204);
	try {
		{
			await set(theme);
			await page.setViewportSize({ width: 390, height: 900 });
			await page.goto('/book/main-hotel');
			await page.waitForLoadState('networkidle');
			await pickDates(page, [day(50), day(51)]);
			const deluxe = page.locator('[data-part="room"]', { has: page.getByRole('heading', { name: 'Deluxe' }) });
			await deluxe.getByRole('heading', { name: 'Deluxe' }).waitFor();
			const fold = deluxe.locator('[data-part="rates-fold"] > summary');
			if (await fold.count()) await fold.click();
			await deluxe.getByRole('button', { name: en['guest.select'] }).first().click();
			await page.getByLabel(en['guest.name']).fill('Theme Guest');
			await page.waitForTimeout(700);
			await page.screenshot({ path: `${out}/${theme}-details.png`, fullPage: true });
		}
	} finally {
		await set('classic');
	}
});
