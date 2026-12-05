import { chromium } from '@playwright/test';
// Shots of the invoice print page at several widths: node loop/print.mjs <lang?>
const lang = process.argv[2] ?? 'en-US';
const b = await chromium.launch({ channel: 'msedge' });
let href = '';
for (const w of [320, 390, 744, 1280]) {
	const ctx = await b.newContext({ baseURL: 'http://127.0.0.1:5814', viewport: { width: w, height: 900 }, locale: lang });
	const page = await ctx.newPage();
	const tok = (await (await page.request.get('/api/csrf')).json()).token;
	await page.request.post('/api/demo/login', { data: { role: 'owner' }, headers: { 'X-CSRF-Token': tok } });
	if (!href) {
		await page.goto('/money/invoices');
		await page.getByRole('button', { name: '000001', exact: true }).click();
		href = await page.getByRole('link', { name: /print/i }).first().getAttribute('href');
	}
	await page.goto(href);
	await page.waitForTimeout(1200);
	const m = await page.evaluate(() => ({ sw: document.documentElement.scrollWidth, cw: document.documentElement.clientWidth, wide: [...document.querySelectorAll('body *')].filter((e) => e.getBoundingClientRect().right > document.documentElement.clientWidth + 1).slice(0, 4).map((e) => e.tagName + '.' + e.className) }));
	console.log(w, m);
	await page.screenshot({ path: `C:/Projects/Hotel PMS/.claude/worktrees/w8-s4/docs/screenshots/loop/invoices/print-${lang}-${w}.png`, fullPage: true });
	await ctx.close();
}
await b.close();
