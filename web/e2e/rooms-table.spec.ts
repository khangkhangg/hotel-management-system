import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers';

test.skip(process.env.HOTEL_DEMO !== '1', 'needs the demo hotel (HOTEL_DEMO=1), which has cleaning tasks');

const shots = process.env.R9_DIR;

// The manager's rooms table: headers sit over their cells, nothing overlaps, row actions share one line,
// and a tablet can still open the details.
for (const [width, height] of [[390, 844], [744, 1133], [1024, 768], [1280, 800]]) {
	test(`rooms table at ${width}`, async ({ page }) => {
		await page.setViewportSize({ width, height });
		await loginAs(page, 'mai@hotel.com');
		await page.goto('/rooms');
		await expect(page.getByRole('heading', { name: /Cleaning today|Room types/ }).first()).toBeVisible();
		await expect(page.getByRole('heading', { name: /Room types/ })).toBeVisible();
		if (shots) await page.screenshot({ path: `${shots}/table-${width}.png`, fullPage: true });
		const bad = await page.evaluate(() => {
			const out: string[] = [];
			const shown = (e: Element) => (e as HTMLElement).offsetParent !== null && getComputedStyle(e).display !== 'none';
			const box = (e: Element) => e.getBoundingClientRect();
			for (const table of [...document.querySelectorAll('main table')].filter(shown)) {
				const heads = [...table.querySelectorAll('thead th')].filter(shown);
				for (const tr of [...table.querySelectorAll('tbody tr')].filter(shown)) {
					const cells = [...tr.children].filter(shown);
					const name = cells[0]?.textContent?.trim().slice(0, 3);
					if (cells.length !== heads.length) out.push(`${name}: ${cells.length} cells under ${heads.length} headers`);
					const range = document.createRange();
					range.selectNodeContents(cells[1]);
					const badge = cells[2]?.firstElementChild;
					if (badge && range.getBoundingClientRect().right > box(badge).left) out.push(`${name}: room type runs under the status`);
					const acts = [...cells.at(-1)!.querySelectorAll('.button')].filter(shown).map((b) => Math.round(box(b).top + box(b).height / 2));
					if (acts.length && Math.max(...acts) - Math.min(...acts) > 4) out.push(`${name}: actions wrap`);
					if (box(tr).right < box(table).right - 2) out.push(`${name}: row line stops short`);
				}
			}
			for (const row of [...document.querySelectorAll('main .typerow')].filter(shown)) {
				const name = box(row.firstElementChild!).left;
				const button = box(row.querySelector('.button')!).left;
				if (innerWidth < 640 && Math.abs(name - button) > 1) out.push(`type row button starts at ${button}, its text at ${name}`);
			}
			if (document.documentElement.scrollWidth > innerWidth) out.push('page scrolls sideways');
			return [...new Set(out)];
		});
		expect(bad).toEqual([]);
		if (width >= 640) {
			const details = page.getByRole('button', { name: /^Details/ }).filter({ visible: true }).first();
			if (!(await details.count())) {
				await page.getByRole('button', { name: /^More.*\d{3}/ }).filter({ visible: true }).first().click();
				await page.getByRole('menuitem', { name: 'Details' }).or(page.getByRole('button', { name: 'Details', exact: true })).filter({ visible: true }).first().click();
			} else await details.click();
			await expect(page.getByRole('dialog').first()).toBeVisible();
		}
	});
}
