import { chromium } from '@playwright/test';
import fs from 'node:fs';
export const base = 'http://127.0.0.1:5805';
let b;
export async function run(email, widths, fn, { lang = '', screen }) {
	b ??= await chromium.launch({ channel: 'msedge' });
	for (const w of widths) {
		const ctx = await b.newContext({ baseURL: base, viewport: { width: w, height: 900 }, locale: lang || 'en-US' });
		const page = await ctx.newPage();
		const r = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
		if (r.status() !== 204) throw new Error('login ' + r.status());
		if (lang) await ctx.addCookies([{ name: 'lang', value: lang, url: base }]);
		const who = email.split('@')[0];
		const snap = async (state, { full = true } = {}) => {
			const out = `../docs/screenshots/loop/${screen}`;
			fs.mkdirSync(out, { recursive: true });
			await page.waitForTimeout(400);
			const m = await page.evaluate(() => {
				const de = document.documentElement;
				const small = [...document.querySelectorAll('a,button,input,select,textarea,[role=tab]')].filter((e) => { const r = e.getBoundingClientRect(); const cs = getComputedStyle(e); return r.width > 0 && r.height > 0 && cs.visibility !== 'hidden' && (r.height < 44 || r.width < 44) && !(e instanceof HTMLInputElement && ['checkbox', 'radio', 'hidden'].includes(e.type)); }).map((e) => `${e.tagName.toLowerCase()}:${(e.getAttribute('aria-label') || e.textContent || '').trim().slice(0, 22)}:${Math.round(e.getBoundingClientRect().width)}x${Math.round(e.getBoundingClientRect().height)}`);
				return { over: de.scrollWidth > de.clientWidth, sw: de.scrollWidth, small };
			});
			await page.screenshot({ path: `${out}/${who}-${state}-${w}.png`, fullPage: full });
			console.log(who, state, w, m.over ? 'OVERFLOW ' + m.sw : 'ok', 'small:', m.small.length, m.small.slice(0, 8).join(' | '));
		};
		try { await fn(page, snap, w); } catch (e) { console.log('ERR', who, w, String(e).slice(0, 300)); }
		await ctx.close();
	}
}
export const done = () => b?.close();
