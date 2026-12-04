import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import en from '../messages/en.json' with { type: 'json' };
import es from '../messages/staff.es.json' with { type: 'json' };
import pt from '../messages/staff.pt.json' with { type: 'json' };
import zh from '../messages/staff.zh-Hans.json' with { type: 'json' };
import { englishLeft, outsideScreen } from './journey-checks';

// The staff sign-in in three languages and right to left (the app sets dir on the page, as languages.spec does).
const modes = [
	{ name: 'es', lang: 'es', dir: 'ltr', words: es },
	{ name: 'zh-Hans', lang: 'zh-Hans', dir: 'ltr', words: zh },
	{ name: 'pt', lang: 'pt', dir: 'ltr', words: pt },
	{ name: 'es right to left', lang: 'es', dir: 'rtl', words: es }
] as const;
const roles = [
	{ role: 'owner', label: 'Owner', description: 'Sees everything: money, prices, team and settings.' },
	{ role: 'front_desk', label: 'Front desk', description: 'Arrivals, check-in, bookings, payments and guest messages.' },
	{ role: 'kitchen', label: 'Kitchen', description: 'Meal packages, dishes, orders and diet notes.' }
];
const password = 'twelve chars ok';

async function open(page: Page, m: (typeof modes)[number], width: number) {
	await page.setViewportSize({ width, height: 800 });
	await page.addInitScript((code) => localStorage.setItem('staffLocale', code), m.lang);
	await page.route('**/api/demo/roles', (r) => r.fulfill({ json: roles }));
	// The code step is reached with a stub, so a run of tests never trips the real sign-in limit.
	await page.route('**/api/sign-in', (r) => r.fulfill({ json: { next: 'code' } }));
	await page.goto('/sign-in');
	await page.waitForLoadState('networkidle');
	if (m.dir === 'rtl') await page.evaluate(() => (document.documentElement.dir = 'rtl'));
}

async function audit(page: Page, m: (typeof modes)[number], where: string) {
	const w = m.words as Record<string, string>;
	expect(await page.evaluate(() => [document.documentElement.lang, document.documentElement.dir]), `${where} lang and dir`).toEqual([m.lang, m.dir]);
	expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth), `${where} sideways scroll`).toBe(true);
	expect(await outsideScreen(page), `${where} outside the screen`).toEqual([]);
	expect(await englishLeft(page, en as Record<string, string>, w), `${where} still English`).toEqual([]);
	const cut = await page.evaluate(() => [...document.querySelectorAll<HTMLElement>('button, a, label, h1, h2, p')].filter((e) => e.offsetParent && e.scrollWidth > e.clientWidth + 1 && getComputedStyle(e).overflow !== 'visible').map((e) => (e.textContent ?? '').trim().slice(0, 30)));
	expect(cut, `${where} cut text`).toEqual([]);
	const axe = (await new AxeBuilder({ page }).analyze()).violations.map((v) => `${v.id}: ${v.nodes[0]?.html}`);
	expect(axe, `${where} axe`).toEqual([]);
}

for (const m of modes)
	for (const width of [320, 390, 1280])
		test(`sign-in, demo door and code step in ${m.name} at ${width}px`, async ({ page }) => {
			await open(page, m, width);
			await audit(page, m, 'sign-in');
			// An email and a password are typed left to right even on a right-to-left page.
			if (m.dir === 'rtl') expect(await page.locator('input[type=email], input[type=password]').evaluateAll((l) => l.map((i) => getComputedStyle(i).direction)), 'sign-in input direction').toEqual(['ltr', 'ltr']);

			await page.getByRole('button', { name: (m.words as Record<string, string>)['signIn.demoTitle'] }).click();
			await expect(page.getByRole('dialog')).toBeVisible();
			await expect(page.getByRole('button', { name: new RegExp((m.words as Record<string, string>)['signIn.demoTry'].replace('{role}', '.*')) })).toHaveCount(3);
			await audit(page, m, 'demo door');
			await page.keyboard.press('Escape');

			await page.locator('input[type=email]').fill('daniel@hotel.com');
			await page.locator('input[type=password]').fill(password);
			await page.locator('button[type=submit]').click();
			await expect(page.getByLabel((m.words as Record<string, string>)['code.label'], { exact: true })).toBeVisible();
			await audit(page, m, 'code step');
			// An email and a code read left to right even on a right-to-left page.
			const dirs = await page.evaluate(() => [...document.querySelectorAll('input:not([type=checkbox])')].map((i) => getComputedStyle(i).direction));
			if (m.dir === 'rtl') expect(dirs, 'code input direction').toEqual(['ltr']);
			if (m.dir === 'rtl') expect(await page.locator('.note').textContent(), 'masked email isolated').toContain('⁨d***@hotel.com⁩');
		});
