// Screen loop helper. Usage: node loop/shoot.mjs shots.json
// shots.json: [{screen,state,path,email,widths:[390,744,1280],steps:[{click,fill:[label,v],press,wait,text}],cookies}]
import { chromium } from '@playwright/test';
import fs from 'node:fs';
import path from 'node:path';

const web = `http://127.0.0.1:${process.env.E2E_WEB_PORT ?? 5801}`;
const root = path.resolve(import.meta.dirname, '..', '..', 'docs', 'screenshots', 'loop');
const shots = JSON.parse(fs.readFileSync(process.argv[2], 'utf8'));
const browser = await chromium.launch({ channel: 'msedge' });

const measure = () => {
	const vis = (e) => { const r = e.getBoundingClientRect(); const s = getComputedStyle(e); return r.width > 0 && r.height > 0 && s.visibility !== 'hidden' && s.display !== 'none'; };
	const small = [...document.querySelectorAll('button,a[href],input:not([type=hidden]),select,textarea,[role=button],[role=tab]')]
		.filter(vis).map((e) => ({ e, r: e.getBoundingClientRect() })).filter(({ r }) => r.height < 44 || r.width < 44);
	const clipped = [...document.querySelectorAll('body *')].filter(vis).filter((e) => e.scrollWidth > e.clientWidth + 1 && ['hidden', 'clip'].includes(getComputedStyle(e).overflowX) && e.children.length === 0);
	return {
		innerWidth, scrollWidth: document.documentElement.scrollWidth,
		overflow: document.documentElement.scrollWidth > innerWidth,
		small: small.length,
		smallSample: small.slice(0, 6).map(({ e, r }) => `${e.tagName}:${(e.getAttribute('aria-label') || e.textContent || '').trim().slice(0, 24)} ${Math.round(r.width)}x${Math.round(r.height)}`),
		clipped: clipped.slice(0, 5).map((e) => (e.textContent || '').trim().slice(0, 40)),
		rawKeys: (document.body.innerText.match(/\b[a-z]+\.[a-z_]+\.[a-z_]+\b/g) || []).filter((k) => /^(msgs|nav|today|inbox|cal|book|stay|kiosk|common)\./.test(k)).slice(0, 5),
		h1: document.querySelectorAll('h1').length
	};
};

for (const s of shots) {
	for (const w of s.widths ?? [390, 744, 1280]) {
		const ctx = await browser.newContext({ baseURL: web, viewport: { width: w, height: 900 }, locale: s.locale });
		const page = await ctx.newPage();
		if (s.role) {
			const tok = (await (await page.request.get('/api/csrf')).json()).token;
			const r = await page.request.post('/api/demo/login', { data: { role: s.role }, headers: { 'X-CSRF-Token': tok } });
			if (!r.ok()) throw new Error(`demo login ${s.role} ${r.status()}`);
		} else if (s.email) {
			const r = await page.request.get(`/api/test/login?email=${encodeURIComponent(s.email)}`);
			if (r.status() !== 204) throw new Error(`login ${s.email} ${r.status()}`);
		}
		if (s.pre) await page.addInitScript(s.pre);
		await page.goto(s.path);
		await page.waitForLoadState('networkidle').catch(() => {});
		await page.waitForTimeout(s.settle ?? 1500);
		for (const st of s.steps ?? []) {
			if (st.click) await page.getByText(st.click, { exact: st.exact ?? false }).first().click();
			if (st.clickRole) await page.getByRole(st.clickRole[0], { name: st.clickRole[1], exact: st.exact ?? false }).first().click();
			if (st.fill) await page.getByLabel(st.fill[0]).first().fill(st.fill[1]);
			if (st.press) await page.keyboard.press(st.press);
			if (st.eval) await page.evaluate(st.eval);
			await page.waitForTimeout(st.wait ?? 600);
		}
		const dir = path.join(root, s.screen);
		fs.mkdirSync(dir, { recursive: true });
		const base = path.join(dir, `${s.state}-${w}`);
		await page.screenshot({ path: `${base}.png`, fullPage: true });
		const m = await page.evaluate(measure);
		const text = await page.evaluate(() => document.body.innerText);
		fs.writeFileSync(`${base}.txt`, text);
		console.log(JSON.stringify({ screen: s.screen, state: s.state, w, url: page.url().replace(web, ''), ...m }));
		await ctx.close();
	}
}
await browser.close();
