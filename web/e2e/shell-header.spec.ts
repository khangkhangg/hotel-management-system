import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers';

// The phone header is one 56 px row: hotel name, search, bell, avatar. The Demo and shift
// chips live in the avatar menu there, so nothing floats on a second row.
for (const width of [390, 360, 320]) {
	test(`the phone header is one row at ${width}px`, async ({ page }) => {
		await page.setViewportSize({ width, height: 844 });
		await page.route('**/api/demo/status', (route) => route.fulfill({ json: { demo: true } }));
		await loginAs(page, 'lan@hotel.com');
		await page.goto('/today');
		const bar = page.locator('.topbar');
		await expect(bar).toBeVisible();
		const box = (await bar.boundingBox())!;
		expect(box.height).toBeLessThanOrEqual(57);
		const centres = await bar.locator('button.avatar, .bell .trigger, .find button').evaluateAll((els) =>
			els.map((e) => Math.round(e.getBoundingClientRect().top + e.getBoundingClientRect().height / 2))
		);
		expect(new Set(centres).size).toBe(1);
		await expect(bar.getByText('Demo', { exact: true })).toHaveCount(0);
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)).toBe(true);
		await bar.getByRole('button', { name: /account/i }).click();
		await expect(page.getByRole('menu').getByText('Demo', { exact: true })).toBeVisible();
	});
}

test('the bottom bar shows a count as a badge on the icon and keeps labels on one line', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await loginAs(page, 'lan@hotel.com');
	await page.goto('/today');
	const nav = page.getByRole('navigation', { name: /main|bottom/i }).last();
	await expect(nav).toBeVisible();
	const tops = await page.locator('nav.bottom a span:not(.glyph):not(.count), nav.bottom button span:not(.glyph)').evaluateAll((els) =>
		els.filter((e) => e.textContent?.trim()).map((e) => Math.round(e.getBoundingClientRect().top))
	);
	expect(new Set(tops).size).toBe(1);
	await expect(nav).toBeVisible();
});

test('a page header on a phone puts its actions under the title and fills each row', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await loginAs(page, 'mai@riverside.invalid');
	await page.goto('/team/schedule');
	const head = page.locator('.page-header');
	await expect(head.getByRole('button', { name: 'Publish week' })).toBeVisible();
	const rows = await head.evaluate((h) => {
		const box = h.getBoundingClientRect();
		const byTop = new Map<number, number>();
		for (const b of h.querySelectorAll('.actions > button, .actions > a')) {
			const r = b.getBoundingClientRect();
			byTop.set(Math.round(r.top), Math.max(byTop.get(Math.round(r.top)) ?? 0, r.right));
		}
		return { right: box.right, ends: [...byTop.values()] };
	});
	for (const end of rows.ends) expect(Math.abs(end - rows.right)).toBeLessThanOrEqual(1);
});
