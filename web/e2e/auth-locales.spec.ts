import { expect, test } from '@playwright/test';

// The sign-in form never arrives filled in, and it holds together in every staff language and in RTL.
const pages = ['/sign-in', '/sign-up', '/reset', '/invite/not-a-real-token', '/install', '/no-such-page'];

for (const lang of ['en', 'es', 'zh-Hans', 'pt', 'vi', 'rtl']) {
	for (const width of [320, 390, 1280]) {
		test(`auth pages in ${lang} at ${width}px: empty fields, no sideways scroll, 44 px controls on phones and tablets`, async ({ page }) => {
			await page.setViewportSize({ width, height: 800 });
			await page.addInitScript((l) => { if (l !== 'rtl') localStorage.setItem('staffLocale', l); }, lang);
			for (const path of pages) {
				await page.goto(path);
				await page.waitForLoadState('networkidle');
				if (lang === 'rtl') await page.evaluate(() => (document.documentElement.dir = 'rtl'));
				const r = await page.evaluate(() => ({
					over: document.documentElement.scrollWidth - document.documentElement.clientWidth,
					filled: [...document.querySelectorAll<HTMLInputElement>('input[type=email], input[type=password], input[type=text]')].filter((i) => i.value).length,
					small: [...document.querySelectorAll<HTMLElement>('button, a[href], input, select')].filter((e) => { const b = e.getBoundingClientRect(); return b.width > 0 && b.height > 0 && b.height < (innerWidth < 1024 ? 44 : 36) && !e.closest('.visually-hidden') && getComputedStyle(e).position !== 'absolute'; }).map((e) => `${e.tagName}:${(e.textContent || (e as HTMLInputElement).name || '').trim().slice(0, 20)}:${Math.round(e.getBoundingClientRect().height)}`),
					raw: /\b[a-z]+\.[a-z]+[A-Z]\w*\b/.test(document.body.innerText)
				}));
				expect.soft(r.over, `${path} overflow`).toBeLessThanOrEqual(0);
				expect.soft(r.filled, `${path} prefilled`).toBe(0);
				expect.soft(r.small, `${path} small controls`).toEqual([]);
				expect.soft(r.raw, `${path} raw key`).toBe(false);
			}
		});
	}
}
