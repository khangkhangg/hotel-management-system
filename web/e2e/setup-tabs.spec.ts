import { expect, test } from '@playwright/test';
import { tabsFor } from '../src/lib/nav.ts';

for (const width of [390, 744, 1280, 1450]) {
	test(`every Setup screen is reachable at ${width} with no sideways scrolling`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await page.request.get('/api/test/login?email=owner@hotel.com');
		await page.goto('/setup');
		const nav = page.getByRole('navigation', { name: 'Setup' });
		await expect(nav.locator('.segmented').getByRole('tab').first()).toBeVisible();
		const found: string[] = [];
		let first = '';
		for (const group of await nav.locator('.segmented').getByRole('tab').all()) {
			await group.click();
			// the links change once the group's first screen has opened
			if (first) await expect(nav.locator('.screens').getByRole('tab').first()).not.toHaveAttribute('href', first);
			await expect(group).toHaveAttribute('aria-selected', 'true');
			first = (await nav.locator('.screens').getByRole('tab').first().getAttribute('href'))!;
			for (const link of await nav.locator('.screens').getByRole('tab').all()) {
				await expect(link).toBeInViewport({ ratio: 1 });
				found.push((await link.getAttribute('href'))!);
			}
			// neither the page nor any box in the tab bar is wider than what it shows
			expect(
				await nav.evaluate((el) =>
					[document.documentElement, el, ...el.querySelectorAll('*')].filter((x) => x.clientWidth && x.scrollWidth > x.clientWidth).map((x) => x.outerHTML.slice(0, 80))
				)
			).toEqual([]);
		}
		expect(found.sort()).toEqual(tabsFor('owner', '/setup').map((t) => t.href).sort());
	});
}
