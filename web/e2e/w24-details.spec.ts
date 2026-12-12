import { test } from '@playwright/test';
import { pickStay, selectRoom } from './auto-helpers';

// Renders of the details step (with the extras it offers) for the design review: set W24_OUT to keep them.
const themes = ['elegant', 'simple', 'modern', 'classic', 'busy', 'tech', 'retreat'];
const out = process.env.W24_OUT ?? '';
const day = (n: number) => new Date(Date.now() + n * 86400000).toISOString().slice(0, 10);

for (const theme of themes) {
	test(`${theme}: the details step renders`, async ({ page }) => {
		test.skip(!out, 'pictures only');
		await page.setViewportSize({ width: 390, height: 900 });
		await page.goto(`/book/main-hotel?preview=1&theme=${theme}`);
		await page.waitForLoadState('networkidle');
		await pickStay(page, day(10), day(12)).catch(() => {});
		await selectRoom(page);
		await page.waitForTimeout(800);
		await page.screenshot({ path: `${out}/${theme}-details.png`, fullPage: true });
	});
}
