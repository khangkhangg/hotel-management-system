import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { readFileSync } from 'node:fs';
import { api, loginAs, pickStay, selectRoom } from './auto-helpers';
import { outsideScreen } from './journey-checks';

// The guest booking pages in Vietnamese, Arabic (right to left) and German (no German file, so English text made 40% longer),
// with every label grown 40% as well, from the search to the confirmation, at 320 and 390 px.
const modes = [{ code: 'vi', dir: 'ltr' }, { code: 'ar', dir: 'rtl' }, { code: 'de', dir: 'ltr' }] as const;
const read = (c: string) => JSON.parse(readFileSync(`messages/guest.${c}.json`, 'utf8')) as Record<string, string>;
const en = read('en');
const has = (c: string) => { try { read(c); return true; } catch { return false; } };
const t = (code: string, key: string) => ((has(code) ? read(code) : en)[key] ?? en[key]).replace(/\{(\w+)\}/g, '');
const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);

test.beforeEach(async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	expect((await api(page, 'PUT', '/api/payment-types/bank_transfer', { enabled: true, holdHours: 24, bankDetails: 'Bank: ACB\nIBAN: 123 456' })).status).toBe(204);
	expect((await api(page, 'PUT', '/api/site/policy-ack', { required: false })).status).toBe(204);
	await page.context().clearCookies();
});

/** Makes every label 40% longer, as German would, once; a second call leaves grown text alone. */
async function grow(page: Page) {
	await page.evaluate(() => {
		const w = window as unknown as { grown?: WeakSet<Node> };
		const grown = (w.grown ??= new WeakSet());
		const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
		for (let n; (n = walker.nextNode()); ) {
			const text = n.nodeValue?.trim() ?? '';
			if (!text || grown.has(n) || !n.parentElement?.closest('button, [role=tab], summary, a, label, h1, h2, h3, p, span')) continue;
			if (n.parentElement.closest('script,style,input,textarea')) continue;
			grown.add(n);
			n.nodeValue = text + ' ' + 'Verwaltung '.repeat(Math.ceil((text.length * 0.4) / 11)).slice(0, Math.max(3, Math.round(text.length * 0.4))).trim();
		}
	});
}

async function check(page: Page, where: string, code: string) {
	await page.waitForTimeout(300);
	await grow(page);
	const r = await page.evaluate(() => {
		const w = document.documentElement.clientWidth;
		const small = [...document.querySelectorAll<HTMLElement>('button, select, input:not([type=radio]):not([type=checkbox])')]
			.filter((e) => e.offsetParent && e.getBoundingClientRect().height < 43.5)
			.map((e) => `${e.tagName} ${e.textContent?.trim().slice(0, 20)} ${Math.round(e.getBoundingClientRect().height)}`);
		const clipped = [...document.querySelectorAll<HTMLElement>('button,[role=tab],summary,a')]
			.filter((e) => e.offsetParent && (e.scrollWidth > e.clientWidth + 4 || e.scrollHeight > e.clientHeight + 4))
			.map((e) => `${e.textContent?.trim().slice(0, 40)} ${e.scrollWidth}x${e.scrollHeight} in ${e.clientWidth}x${e.clientHeight}`);
		return { sideways: document.documentElement.scrollWidth > w, small, clipped };
	});
	expect(r.sideways, `${where} scrolls sideways: ${(await outsideScreen(page)).join(' | ')}`).toBe(false);
	expect(r.small, `${where} small controls`).toEqual([]);
	expect(r.clipped, `${where} cuts button text`).toEqual([]);
	const raw = await page.evaluate((keys) => {
		const seen = new Set<string>();
		const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
		for (let n; (n = walker.nextNode()); ) {
			for (const m of (n.nodeValue ?? '').matchAll(/[a-z][A-Za-z0-9]*(?:\.[A-Za-z0-9_-]+)+|\{\w+\}/g)) if (keys.includes(m[0]) || m[0].startsWith('{')) seen.add(m[0]);
		}
		return [...seen];
	}, Object.keys(en));
	expect(raw, `${where} raw keys`).toEqual([]);
	if (has(code)) {
		const left = await page.evaluate(({ e, words }) => {
			const text = document.body.innerText;
			return Object.entries(e).filter(([k, v]) => v.length > 12 && !v.includes('{') && words[k] && words[k] !== v && text.includes(v)).map(([k]) => k).slice(0, 5);
		}, { e: en, words: read(code) });
		expect(left, `${where} still English`).toEqual([]);
	}
	// The grown labels no longer match their own aria-label, which is the point; that rule is left to the other specs.
	const axe = await new AxeBuilder({ page }).disableRules(['label-content-name-mismatch']).analyze();
	expect(axe.violations.map((v) => `${v.id}: ${v.nodes[0]?.html.slice(0, 80)}`), `${where} axe`).toEqual([]);
}

let n = 0;
for (const m of modes) {
	for (const width of [320, 390]) {
		test(`booking pages in ${m.code} with long labels at ${width}px`, async ({ page }) => {
			test.setTimeout(120_000);
			const from = 22 + 4 * n++;
			await page.setViewportSize({ width, height: 900 });
			await page.goto(`/book/main-hotel?lang=${m.code}`);
			await page.waitForLoadState('networkidle');
			await page.evaluate(({ lang, dir }) => { document.documentElement.lang = lang; document.documentElement.dir = dir; }, { lang: m.code, dir: m.dir });
			await expect(page.locator('html')).toHaveAttribute('dir', m.dir);
			await check(page, `${m.code} ${width}px search`, m.code);

			await pickStay(page, day(from), day(from + 2), { opener: new RegExp(`^(${t(m.code, 'guest.arrive')}|${t(m.code, 'guest.change')})`), go: t(m.code, 'guest.search') });
			await selectRoom(page, t(m.code, 'guest.select'));
			await expect(page.getByLabel(new RegExp(t(m.code, 'guest.name')))).toBeVisible();
			await check(page, `${m.code} ${width}px details`, m.code);

			await page.getByLabel(new RegExp(t(m.code, 'guest.name'))).fill('Omar Haddad');
			await page.getByLabel(new RegExp(t(m.code, 'guest.email'))).first().fill('omar@example.com');
			await page.getByRole('radio', { name: new RegExp(t(m.code, 'guest.pay.bank_transfer')) }).check();
			await page.getByRole('button', { name: new RegExp(t(m.code, 'guest.confirm')) }).click();
			await expect(page.getByRole('heading', { level: 2 }).first()).toBeVisible();
			await check(page, `${m.code} ${width}px confirmation`, m.code);
		});
	}
}
