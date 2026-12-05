import { chromium } from '@playwright/test';
import fs from 'node:fs';
const WEB = 'http://127.0.0.1:5815', OUT = '../docs/screenshots/loop';
const [,, route, role, state = 'base', widths = '390,744,1280,320'] = process.argv;
const email = { owner: 'owner@hotel.com', manager: 'mai@hotel.com', front: 'daniel@hotel.com', kitchen: 'kitchen@hotel.com', hk: 'tuan@hotel.com', revenue: 'rita@hotel.com' }[role];
const name = route.replace(/^\//, '').replace(/\//g, '-') || 'root';
const b = await chromium.launch({ channel: 'msedge' });
for (const w of widths.split(',').map(Number)) {
	const ctx = await b.newContext({ viewport: { width: w, height: 900 }, locale: process.env.LOC || 'en' });
	if (process.env.STAFF) await ctx.addInitScript((c) => localStorage.setItem('staffLocale', c), process.env.STAFF);
	const page = await ctx.newPage();
	await page.request.get(`${WEB}/api/test/login?email=${email}`);
	await page.goto(WEB + route); await page.waitForLoadState('networkidle'); await page.waitForTimeout(Number(process.env.WAIT||2500));
	if (process.env.RTL) await page.evaluate(() => (document.documentElement.dir = 'rtl'));
	const m = await page.evaluate(() => {
		const sw = document.documentElement.scrollWidth, cw = document.documentElement.clientWidth;
		const small = [...document.querySelectorAll('a,button,input,select,textarea,[role=tab],[role=button]')].filter((e) => { const r = e.getBoundingClientRect(); return r.width > 0 && r.height > 0 && (r.height < 44 || r.width < 44) && getComputedStyle(e).visibility !== 'hidden' && e.type !== 'hidden'; }).map((e) => `${e.tagName.toLowerCase()}:${(e.getAttribute('aria-label') || e.textContent || e.name || '').trim().slice(0, 24)}:${Math.round(e.getBoundingClientRect().width)}x${Math.round(e.getBoundingClientRect().height)}`);
		const clipped = [...document.querySelectorAll('body *')].filter((e) => e.scrollWidth > e.clientWidth + 1 && getComputedStyle(e).overflowX !== 'visible' && e.clientWidth > 0 && !e.closest('[data-scroll],table,.visually-hidden')&&!e.classList.contains('visually-hidden')&&!String(e.className).includes('svelte-g9c1iq')).map((e) => e.tagName + '.' + String(e.className).slice(0, 30)).slice(0, 8);
		return { sw, cw, small, clipped };
	});
	const dir = `${OUT}/${name}`; fs.mkdirSync(dir, { recursive: true });
	await page.screenshot({ path: `${dir}/${role}-${state}-${w}.png`, fullPage: true });
	console.log(role, route, w, 'overflow', m.sw > m.cw ? `YES ${m.sw}>${m.cw}` : 'no', 'small', m.small.length, m.small.slice(0, 12).join(' | '), 'clipped', m.clipped.join(','));
	await ctx.close();
}
await b.close();
