import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers.ts';

test.use({ serviceWorkers: 'block' });

test('Vietnamese day labels of the 14 nights do not run into each other on a phone', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
	await page.setViewportSize({ width: 390, height: 1000 });
	await page.goto('/today');
	const days = page.locator('.bars .day:not(.lastyear)');
	await expect(days).toHaveCount(14, { timeout: 30_000 });
	// the drawn text, not the box: a label wider than its column spills over the next one
	const boxes = await days.evaluateAll((els) => els.map((e) => {
		const range = document.createRange();
		range.selectNodeContents(e);
		const text = range.getBoundingClientRect();
		const column = e.parentElement!.getBoundingClientRect();
		return { spill: Math.max(column.left - text.left, text.right - column.right) };
	}));
	expect(boxes.filter((b) => b.spill > 0.5)).toEqual([]);
	await page.screenshot({ path: `${process.env.SHOTS ?? 'test-results'}/today-nights-vi-390.png`, fullPage: true });
});
