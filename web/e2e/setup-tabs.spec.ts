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
			const before = page.url();
			await group.click();
			if (found.length) await expect(page).not.toHaveURL(before); // the group's first screen opens, so the picker or links are the new group's
			await expect(group).toHaveAttribute('aria-selected', 'true');
			const picker = nav.getByRole('combobox', { name: 'Setup' });
			if (await picker.count()) {
				// on a phone a group with more than 3 screens is one picker, not wrapped links
				for (const value of await picker.locator('option').evaluateAll((o) => o.map((x) => (x as HTMLOptionElement).value))) {
					const href = tabsFor('owner', '/setup').find((t) => t.id === value)!.href;
					await picker.selectOption(value);
					await expect(page).toHaveURL(href);
					found.push(href);
				}
			} else {
			// the links change once the group's first screen has opened
			if (first) await expect(nav.locator('.screens').getByRole('tab').first()).not.toHaveAttribute('href', first);
			await expect(group).toHaveAttribute('aria-selected', 'true');
			first = (await nav.locator('.screens').getByRole('tab').first().getAttribute('href'))!;
			for (const link of await nav.locator('.screens').getByRole('tab').all()) {
				await expect(link).toBeInViewport({ ratio: 1 });
				found.push((await link.getAttribute('href'))!);
			}
			}
			// neither the page nor any box in the tab bar is wider than what it shows
			expect(
				await nav.evaluate((el) =>
					[document.documentElement, el, ...el.querySelectorAll('*')].filter((x) => x.clientWidth && x.scrollWidth > x.clientWidth && !x.classList.contains('visually-hidden')).map((x) => x.outerHTML.slice(0, 80))
				)
			).toEqual([]);
		}
		expect(found.sort()).toEqual(tabsFor('owner', '/setup').map((t) => t.href).sort());
	});
}
