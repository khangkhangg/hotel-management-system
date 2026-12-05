import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers';

// The last content of a page must clear the phone bottom bar by a full section gap (24 px).
for (const width of [320, 390]) {
	test(`the end of each page clears the bottom bar at ${width}px`, async ({ page }) => {
		await page.setViewportSize({ width, height: 700 });
		await loginAs(page, 'lan@hotel.com');
		for (const path of ['/today', '/inbox', '/calendar', '/guests', '/rooms', '/setup/staff']) {
			await page.goto(path);
			await expect(page.locator('nav.bottom')).toBeVisible();
			await page.waitForTimeout(600);
			await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight));
			const gap = await page.evaluate(() => {
				const bar = document.querySelector('nav.bottom')!.getBoundingClientRect();
				const main = document.querySelector('#main')!;
				// Content inside a box that scrolls on its own is only counted as far as the box shows it.
				const shown = (e: Element) => {
					let bottom = e.getBoundingClientRect().bottom;
					for (let a = e.parentElement; a && a !== main; a = a.parentElement) {
						if (getComputedStyle(a).overflowY !== 'visible') bottom = Math.min(bottom, a.getBoundingClientRect().bottom);
					}
					return bottom;
				};
				const kids = [...main.querySelectorAll('*')].filter((e) => {
					const r = e.getBoundingClientRect();
					const folded = e.closest('details:not([open])') && !e.closest('summary') && e.tagName !== 'SUMMARY';
					return r.width > 0 && r.height > 0 && !folded && getComputedStyle(e).position !== 'fixed';
				});
				return bar.top - Math.max(...kids.map(shown));
			});
			expect(gap, `${path} last content to the bar`).toBeGreaterThanOrEqual(24);
		}
	});
}
