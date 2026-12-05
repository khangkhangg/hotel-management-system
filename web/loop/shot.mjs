// usage: node loop/shot.mjs <screen> <state> <path> <email> [widths=390,744,1280] [lang]
import { chromium } from '@playwright/test';
import fs from 'node:fs';
const [screen, state, path, email, ws = '390,744,1280', lang = ''] = process.argv.slice(2);
const base = 'http://127.0.0.1:5805';
const out = `../docs/screenshots/loop/${screen}`;
fs.mkdirSync(out, { recursive: true });
const b = await chromium.launch({ channel: 'msedge' });
for (const w of ws.split(',').map(Number)) {
	const ctx = await b.newContext({ baseURL: base, viewport: { width: w, height: 900 }, locale: lang || 'en-US' });
	const page = await ctx.newPage();
	const r = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	if (r.status() !== 204) throw new Error('login ' + r.status());
	if (lang) await ctx.addCookies([{ name: 'lang', value: lang, url: base }]);
	await page.goto(path, { waitUntil: 'networkidle' });
	await page.waitForTimeout(600);
	const m = await page.evaluate(() => {
		const de = document.documentElement;
		const small = [...document.querySelectorAll('a,button,input,select,textarea,[role=tab],[role=button]')].filter((e) => { const r = e.getBoundingClientRect(); const cs = getComputedStyle(e); return r.width > 0 && r.height > 0 && cs.visibility !== 'hidden' && (r.height < 44 || r.width < 44) && !(e instanceof HTMLInputElement && ['checkbox', 'radio', 'hidden'].includes(e.type)); }).map((e) => `${e.tagName.toLowerCase()}:${(e.getAttribute('aria-label') || e.textContent || '').trim().slice(0, 24)}:${Math.round(e.getBoundingClientRect().width)}x${Math.round(e.getBoundingClientRect().height)}`);
		return { sw: de.scrollWidth, cw: de.clientWidth, h: de.scrollHeight, small };
	});
	const f = `${out}/${email.split('@')[0]}-${state}-${w}.png`;
	await page.screenshot({ path: f, fullPage: true });
	console.log(w, 'overflow', m.sw > m.cw, `(${m.sw}/${m.cw})`, 'height', m.h, 'small', m.small.length, m.small.slice(0, 12).join(' | '));
	await ctx.close();
}
await b.close();
