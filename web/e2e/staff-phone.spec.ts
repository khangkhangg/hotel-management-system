import { expect, test, type Locator, type Page } from '@playwright/test';

// The row actions sit in one menu: open the menus in turn until one has the item, then pick it.
async function pickAction(scope: Page | Locator, name: string | RegExp) {
	const page = 'page' in scope && typeof scope.page === 'function' ? scope.page() : (scope as Page);
	const menus = scope.getByRole('button', { name: 'Actions' });
	await menus.first().waitFor();
	for (let i = 0, n = await menus.count(); i < n; i++) {
		await menus.nth(i).click();
		const item = page.getByRole('menuitem', { name });
		if (await item.first().waitFor({ timeout: 1000 }).then(() => true, () => false)) return item.first().click();
		await page.keyboard.press('Escape');
	}
	throw new Error(`no row menu has ${name}`);
}

// Staff on a phone: 320 and 390 wide, left-to-right and right-to-left, with very long names and
// German-length labels (design system: text grows 40%). The staff app has English only, so the
// language is simulated like in languages.spec.ts.
const person = 'Nguyen Thi Minh Khai Phuong Anh Hoang Gia Bao Tran Le Quoc Dung Pham Van Thanh';
const rows = [
	{ id: 'u1', name: person, email: 'nguyen.thi.minh.khai.phuong.anh.hoang.gia.bao@a-very-long-hotel-company-name.example.com', role: 'front_desk', propertyName: 'The Grand Riverside Boutique Hotel and Spa Saigon Old Quarter', lastSignInAt: '2026-11-20T01:00:00Z', status: 'active' },
	{ id: 'u2', name: '', email: 'invited.person.with.a.long.address@example.com', role: 'revenue', propertyName: 'Main', lastSignInAt: null, status: 'invited' },
	{ id: 'u3', name: 'Old Hand', email: 'old@hotel.com', role: 'housekeeping', propertyName: 'Main', lastSignInAt: null, status: 'deactivated' }
];
const modes = [
	{ name: 'left to right', dir: 'ltr', grow: 0 },
	{ name: 'right to left', dir: 'rtl', grow: 0 },
	{ name: 'German length', dir: 'ltr', grow: 0.4 }
] as const;

async function localize(page: Page, m: (typeof modes)[number]) {
	await page.evaluate(({ dir, grow }) => {
		document.documentElement.dir = dir;
		if (!grow) return;
		const w = window as unknown as { grown?: WeakSet<Node> };
		const seen = (w.grown ??= new WeakSet());
		const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
		for (let n; (n = walker.nextNode()); ) {
			const text = n.nodeValue?.trim() ?? '';
			if (!text || seen.has(n) || !n.parentElement?.closest('button, [role=tab], summary, a.button, label, th')) continue;
			seen.add(n);
			n.nodeValue = text + ' ' + 'Verwaltung '.repeat(Math.ceil((text.length * grow) / 11)).slice(0, Math.max(3, Math.round(text.length * grow))).trim();
		}
	}, m);
}

async function check(page: Page, where: string, narrow: boolean) {
	// the dev server adds each component's CSS as its module loads: measure once the buttons have their size rule
	await page.waitForFunction(() => [...document.querySelectorAll<HTMLElement>('main button, dialog[open] button')].every((e) => parseFloat(getComputedStyle(e).minHeight) > 0));
	// a row menu can mount after that rule check: give every button a moment to reach its size
	await page.waitForFunction((narrow) => !narrow || [...document.querySelectorAll<HTMLElement>('main button, dialog[open] button')].every((e) => !e.offsetParent || e.getBoundingClientRect().height >= 44), narrow, { timeout: 3000 }).catch(() => {});
	const r = await page.evaluate((narrow) => {
		const w = document.documentElement.clientWidth;
		const wide = [...document.querySelectorAll<HTMLElement>('body *')].filter((e) => e.offsetParent && e.getBoundingClientRect().right > w + 1 && !e.closest('[hidden]')).map((e) => `${e.tagName.toLowerCase()}.${e.className}`).slice(0, 5);
		const cut = [...document.querySelectorAll<HTMLElement>('button, [role=tab], summary, a.button')].filter((e) => e.offsetParent && (e.scrollWidth > e.clientWidth + 1 || e.scrollHeight > e.clientHeight + 1)).map((e) => (e.textContent ?? '').trim().slice(0, 40));
		const small = narrow ? [...document.querySelectorAll<HTMLElement>('main button, dialog[open] button')].filter((e) => e.offsetParent && e.getBoundingClientRect().height < 44).map((e) => (e.textContent ?? '').trim().slice(0, 30)) : [];
		return { scrolls: document.documentElement.scrollWidth > w, wide, cut, small };
	}, narrow);
	expect(r.scrolls, `${where} scrolls sideways: ${r.wide.join(' | ')}`).toBe(false);
	expect(r.cut, `${where} cuts button text`).toEqual([]);
	expect(r.small, `${where} has controls under 44px`).toEqual([]);
}

for (const m of modes) {
	for (const width of [320, 390]) {
		test(`staff list and panels at ${width} wide, ${m.name}`, async ({ page }) => {
			await page.request.get('/api/test/login?email=owner@hotel.com');
			await page.route('**/api/staff', (r) => (r.request().method() === 'GET' ? r.fulfill({ json: rows }) : r.fallback()));
			await page.setViewportSize({ width, height: 800 });
			await page.goto('/setup/staff');
			await expect(page.getByText(person).first()).toBeVisible();
			await page.waitForLoadState('networkidle');
			await page.evaluate(() => document.fonts.ready);
			await localize(page, m);
			await check(page, 'list', true);

			await page.getByRole('button', { name: /^Invite/ }).first().click();
			await expect(page.getByRole('dialog')).toBeVisible();
			await localize(page, m);
			await check(page, 'invite panel', true);
			await page.keyboard.press('Escape');

			await pickAction(page, /^Change role/);
			await expect(page.getByRole('dialog')).toBeVisible();
			await localize(page, m);
			await check(page, 'role panel', true);
			await page.keyboard.press('Escape');

			await pickAction(page, /^Deactivate/);
			await expect(page.getByRole('dialog')).toBeVisible();
			await localize(page, m);
			await check(page, 'deactivate dialog', true);
		});
	}
}
