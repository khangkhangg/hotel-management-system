import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

// The staff app has English text only, so a language is simulated: Arabic flips the page to right to left,
// and German and Finnish make every control label 40% longer (design system rule 13).
const modes = [
	{ name: 'Arabic', lang: 'ar', dir: 'rtl', grow: 0 },
	{ name: 'German', lang: 'de', dir: 'ltr', grow: 0.4 }
] as const;

const screens: [email: string, path: string][] = [
	['owner@hotel.com', '/inbox'],
	...['grid', 'rates', 'plans', 'suggestions', 'yield', 'promo-codes'].map((t): [string, string] => ['owner@hotel.com', `/prices/${t}`]),
	...['payments', 'end-of-day', 'payouts', 'reports'].map((t): [string, string] => ['owner@hotel.com', `/money/${t}`]),
	...['', '/staff', '/automations', '/channels', '/branding', '/site-content', '/booking-site', '/activity', '/sync-log', '/chain-plans', '/rules'].map(
		(t): [string, string] => ['owner@hotel.com', `/setup${t}`]
	),
	['tuan@hotel.com', '/rooms'],
	['mai@hotel.com', '/rooms'],
	['mai@hotel.com', '/today'],
	['daniel@hotel.com', '/calendar']
];

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

async function settle(page: Page) {
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => undefined))));
}

/** Sets the language and direction, and grows control labels by `grow` with filler words, as German or Finnish would. */
async function localize(page: Page, m: (typeof modes)[number]) {
	await page.evaluate(({ lang, dir, grow }) => {
		document.documentElement.lang = lang;
		document.documentElement.dir = dir;
		if (!grow) return;
		const w = window as unknown as { grown?: WeakSet<Node> };
		const grown = (w.grown ??= new WeakSet()); // a second call (after a dialog opens) must not grow the same label twice
		const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
		for (let n = walker.nextNode(); n; n = walker.nextNode()) {
			const text = n.nodeValue?.trim() ?? '';
			if (!text || grown.has(n) || !n.parentElement?.closest('button, [role=tab], summary, a.button')) continue;
			grown.add(n);
			n.nodeValue = text + ' ' + 'Verwaltung '.repeat(Math.ceil((text.length * grow) / 11)).slice(0, Math.max(3, Math.round(text.length * grow))).trim();
		}
	}, m);
	// Flipping to right to left moves a segmented thumb, so wait for it to land before axe reads its colours.
	await page.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => null))));
}

/** Controls whose text is cut off, by name. A control is cut when its content is wider or taller than its box. */
async function clipped(page: Page) {
	return page.evaluate(() =>
		[...document.querySelectorAll<HTMLElement>('button, [role=tab], summary, a.button')]
			.filter((e) => e.offsetParent && (e.scrollWidth > e.clientWidth + 1 || e.scrollHeight > e.clientHeight + 1))
			.map((e) => `${e.textContent?.trim().slice(0, 40)} (${e.scrollWidth}x${e.scrollHeight} in ${e.clientWidth}x${e.clientHeight})`)
	);
}

async function check(page: Page, where: string, grow: number) {
	const side = await page.evaluate(() => {
		const w = document.documentElement.clientWidth;
		const culprits = [...document.querySelectorAll<HTMLElement>('body *')].filter((e) => e.offsetParent && e.getBoundingClientRect().right > w + 1).slice(0, 5).map((e) => `${e.tagName}.${e.className} ${Math.round(e.getBoundingClientRect().right)} ${(e.textContent ?? '').trim().slice(0, 30)}`);
		return { ok: document.documentElement.scrollWidth <= w, culprits };
	});
	expect(side.ok, `${where} scrolls sideways: ${side.culprits.join(' | ')}`).toBe(true);
	expect(await clipped(page), `${where} cuts button text`).toEqual([]);
	// Longer visible text no longer matches the English aria-label, which a real translation would change too.
	const result = await new AxeBuilder({ page }).disableRules(grow ? ['label-content-name-mismatch'] : []).analyze();
	expect(result.violations.map((v) => `${v.id}: ${v.nodes[0].html}`), `${where} axe`).toEqual([]);
}

for (const m of modes) {
	for (const width of [390, 744]) {
		for (const [email, path] of screens) {
			test(`${m.name} ${path} (${email.split('@')[0]}) at ${width}`, async ({ page }) => {
				await loginAs(page, email);
				await page.setViewportSize({ width, height: 900 });
				await page.goto(path);
				await expect(page.locator('main .screen h1, main h1').first()).toBeVisible();
				await settle(page);
				await localize(page, m);
				if (process.env.SHOTS && width === 390 && /grid|calendar/.test(path)) await page.screenshot({ path: `../docs/audit-shots/c-languages/${m.lang}${path.replaceAll('/', '-')}.png` });
				await check(page, path, m.grow);
				if (path === '/today' || path === '/calendar') {
					await page.keyboard.press('?');
					await expect(page.getByRole('dialog', { name: 'Keyboard shortcuts' })).toBeVisible();
					await localize(page, m);
					await check(page, `${path} help sheet`, m.grow);
				}
			});
		}
	}
}
