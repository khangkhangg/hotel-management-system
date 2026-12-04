import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers';

// Ten screens people open all day, each at the width of the person who opens it. A screen must load without the page
// jumping (layout shift of 0.1 or less, the "good" line of the Web Vitals), without a console error, without a failed
// request, and with no more JavaScript than the budget below.
//
// JS budget: bytes of JavaScript the browser downloaded for the first load in a fresh browser, as the dev server sends it
// (modules are not minified there, so the numbers are large, but they move when a screen gets heavier). Each budget is
// the average of three runs on 2026-11-26 plus 20 percent (about 10.4 to 11.0 million bytes, and the runs differ by up to 8 percent). When a screen gets heavier on purpose, measure again and move the
// budget in the same commit, with the reason.
const screens: { name: string; path: string; email: string | null; width: number; jsBudget: number }[] = [
	{ name: 'Today (front desk)', path: '/today', email: 'lan@hotel.com', width: 390, jsBudget: 13_200_000 },
	{ name: 'Calendar (front desk)', path: '/calendar', email: 'lan@hotel.com', width: 390, jsBudget: 13_200_000 },
	{ name: 'Inbox (front desk)', path: '/inbox', email: 'lan@hotel.com', width: 390, jsBudget: 12_600_000 },
	{ name: 'Guests (front desk)', path: '/guests', email: 'lan@hotel.com', width: 390, jsBudget: 12_800_000 },
	{ name: 'Payments (front desk)', path: '/money/payments', email: 'lan@hotel.com', width: 390, jsBudget: 12_900_000 },
	{ name: 'Rooms (housekeeping)', path: '/rooms', email: 'tuan@hotel.com', width: 390, jsBudget: 12_900_000 },
	{ name: 'Today (manager)', path: '/today', email: 'mai@hotel.com', width: 744, jsBudget: 12_600_000 },
	{ name: 'Price grid (revenue)', path: '/prices/rates', email: 'rita@hotel.com', width: 744, jsBudget: 12_600_000 },
	{ name: 'Today (owner)', path: '/today', email: 'owner@hotel.com', width: 1280, jsBudget: 12_700_000 },
	{ name: 'Booking page (guest)', path: '/book/main-hotel', email: null, width: 390, jsBudget: 13_300_000 }
];

for (const s of screens) {
	test(`${s.name} at ${s.width}px loads without a layout shift, an error or a failed request, inside its JS budget`, async ({ browser, baseURL }) => {
		const ctx = await browser.newContext({ baseURL, viewport: { width: s.width, height: 900 } });
		const page = await ctx.newPage();
		try {
			if (s.email) await loginAs(page, s.email);
			const errors: string[] = [];
			page.on('console', (m) => m.type() === 'error' && errors.push(`console: ${m.text()}`));
			page.on('pageerror', (e) => errors.push(`page: ${e.message}`));
			page.on('requestfailed', (r) => errors.push(`request failed: ${r.url()} ${r.failure()?.errorText}`));
			let js = 0;
			page.on('response', async (r) => {
				if (r.status() >= 400) errors.push(`response ${r.status()}: ${r.url()}`);
				if ((r.headers()['content-type'] ?? '').includes('javascript')) js += (await r.body().catch(() => Buffer.alloc(0))).length;
			});
			await page.addInitScript(() => {
				const w = window as unknown as { __shift: number; __moved: string[] };
				w.__shift = 0;
				w.__moved = [];
				new PerformanceObserver((list) => {
					for (const e of list.getEntries() as unknown as { value: number; hadRecentInput: boolean; sources: { node?: Element }[] }[]) {
						if (e.hadRecentInput) continue;
						w.__shift += e.value;
						// What moved, so a failure says which part of the page jumped.
						w.__moved.push(`${e.value.toFixed(3)} ${e.sources.map((x) => `${x.node?.tagName}.${x.node?.className}`).join(' ')}`);
					}
				}).observe({ type: 'layout-shift', buffered: true });
			});
			await page.goto(s.path);
			await page.waitForLoadState('networkidle');
			await page.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => undefined))));
			await page.waitForTimeout(1000); // a late shift (a font, a list that fills in) still counts
			const { shift, moved } = await page.evaluate(() => ({ shift: (window as unknown as { __shift: number }).__shift, moved: (window as unknown as { __moved: string[] }).__moved }));
			console.log(`${s.name} ${s.width}px: layout shift ${shift.toFixed(4)}, JS ${js} bytes`);
			expect(errors, 'console errors and failed requests').toEqual([]);
			expect(shift, `layout shift, moved: ${moved.join(' | ')}`).toBeLessThanOrEqual(0.1);
			expect(js, 'JavaScript bytes on first load').toBeLessThanOrEqual(s.jsBudget);
		} finally {
			await ctx.close();
		}
	});
}
