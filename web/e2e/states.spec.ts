import AxeBuilder from '@axe-core/playwright';
import { expect as baseExpect, test, type Page, type Route } from '@playwright/test';
import { loginAs } from './auto-helpers.ts';
import { built, itemsFor, moreFor, tabsFor, type Role } from '../src/lib/nav.ts';

// The three states from docs/mockups/shared/states.html, on every screen a role can reach from its menus.
const people: Record<Role, string> = {
	owner: 'owner@hotel.com',
	manager: 'mai@hotel.com',
	front_desk: 'daniel@hotel.com',
	revenue: 'rita@hotel.com',
	housekeeping: 'tuan@hotel.com'
};

// Screens that are a list of records. The others are dashboards or settings forms, which have no empty state of their own.
const lists = new Set([
	'/calendar', '/inbox', '/guests', '/issues', '/lost-and-found', '/extras', '/reviews', '/risk', '/rooms', '/money/payments', '/money/payouts',
	'/prices/rates','/prices/plans', '/prices/suggestions', '/prices/yield', '/prices/promo-codes', '/setup/staff', '/setup/activity',
	'/setup/sync-log', '/setup/chain-plans', '/meals/orders'
]);

// Roles that cannot add what the empty screen asks for, so there is no next step to offer them.
const readOnly = new Set(['manager /setup/chain-plans', 'revenue /setup/chain-plans', 'front_desk /extras', 'front_desk /rooms', 'front_desk /issues', 'front_desk /lost-and-found', 'housekeeping /rooms']);

// Not built yet (room packages Task 14), so there is nothing to load or retry. Remove a line when its screen is built.
const unbuilt: Record<string, string> = { '/meals/buy': 'The buy list is not ready yet' };

const screensOf = (role: Role) => {
	const hrefs = [...itemsFor(role), ...moreFor(role)].flatMap((i) => {
		const tabs = tabsFor(role, i.href);
		return tabs.length ? tabs.map((t) => t.href) : [i.href];
	});
	return [...new Set(hrefs)].filter((h) => built.some((b) => h === b || (b !== '/' && h.startsWith(b + '/'))) || h === '/');
};

const expect = baseExpect.configure({ timeout: 3000 });
test.use({ serviceWorkers: 'block' }); // a worker answers from its cache, so the routes below would never see the call

// Calls every screen makes (session, bell, live streams) are not the screen's own first call.
const shared = /^\/api\/(me|properties|csrf|notifications|test|sign-out|view-as)(\/|$)|\/stream$/;

/** Holds every API call the screen makes for itself until `release`, then answers each with `answer`. */
async function intercept(page: Page, answer: (route: Route) => Promise<void>) {
	let seen = 0;
	let done = false;
	let release = () => {};
	const gate = new Promise<void>((r) => (release = r));
	await page.route('**/api/**', async (route) => {
		const u = new URL(route.request().url());
		if (route.request().method() !== 'GET' || shared.test(u.pathname)) return route.fallback();
		if (done) return route.fallback();
		seen++;
		await gate;
		await answer(route);
	});
	return { release, seen: () => seen, passThrough: () => (done = true) };
}

// The same answer with every list emptied.
const withoutLists = (v: unknown): unknown =>
	Array.isArray(v) ? [] : v && typeof v === 'object' ? Object.fromEntries(Object.entries(v).map(([k, x]) => [k, withoutLists(x)])) : v;

const noViolations = async (page: Page) => {
	const result = await new AxeBuilder({ page }).analyze();
	expect(result.violations.map((v) => `${v.id}: ${v.nodes[0]?.html}`)).toEqual([]);
};

for (const role of Object.keys(people) as Role[]) {
	for (const path of screensOf(role)) {
		if (unbuilt[path]) {
			test(`${role} ${path}: a screen that is not built yet says so`, async ({ page }) => {
				await page.emulateMedia({ reducedMotion: 'reduce' }); // a screen still fading in fails the contrast check
				await loginAs(page, people[role]);
				await page.goto(path);
				await expect(page.locator('main .empty h2')).toHaveText(unbuilt[path], { timeout: 10_000 }); // a cold dev server compiles the page first
				await expect(page.locator('main [role="alert"]')).toHaveCount(0);
				await noViolations(page);
			});
			continue;
		}

		test(`${role} ${path}: loading shows a skeleton, an error says what failed and retries`, async ({ page }) => {
			await loginAs(page, people[role]);
			const held = await intercept(page, (route) =>
				route.fulfill({ status: 500, contentType: 'application/json', body: JSON.stringify({ error: { code: 'server', message: 'Test failure' } }) })
			);
			await page.goto(path, { waitUntil: 'commit' });
			await expect(page.locator('main')).toBeVisible();
			await page.waitForTimeout(1500);
			test.skip(!held.seen(), 'the screen makes no call of its own');

			await expect(page.locator('main .skeleton').first(), 'loading shows rows, not text').toBeVisible();
			expect(await page.locator('main').innerText()).not.toMatch(/Loading(\.\.\.|…)/);
			await noViolations(page);

			held.release();
			await expect(page.locator('main [role="alert"]').first(), 'the error is announced').toBeVisible();
			await noViolations(page);
			const retry = page.locator('main').getByRole('button', { name: /try again|retry/i });
			const before = await retry.count();
			expect(before, 'a retry button').toBeGreaterThan(0);
			held.passThrough(); // the retry goes to the real server
			await retry.first().click();
			await expect(retry, 'the retry loads the screen').not.toHaveCount(before);
		});

		// Meals today counts portions rather than listing records, so an empty meal is a count of zero.
		if (path === '/meals') test(`${role} ${path}: a meal with nothing to cook says so and names the next one`, async ({ page }) => {
			await loginAs(page, people[role]);
			await page.route('**/api/meals/kitchen*', async (route) => {
				const res = await route.fetch();
				const meal = withoutLists(await res.json()) as object;
				await route.fulfill({ response: res, json: { ...meal, total: 0, waiting: 0, closed: null, next: { slot: 'dinner', date: '2030-01-15', portions: 2 } } });
			});
			await page.goto(path);
			const empty = page.locator('main .empty');
			await expect(empty.locator('h2')).toHaveText(/^Nothing to cook for (Breakfast|Lunch|Dinner)$/, { timeout: 10_000 });
			await expect(empty).toContainText('Next: Dinner,');
			await expect(page.getByRole('button', { name: 'Refresh' })).toBeVisible();
			await noViolations(page);
		});
		if (!lists.has(path)) continue;
		test(`${role} ${path}: an empty list says what belongs here and offers one next step`, async ({ page }) => {
			await loginAs(page, people[role]);
			const held = await intercept(page, async (route) => {
				const res = await route.fetch();
				const body = await res.json().catch(() => null);
				const none = JSON.stringify(withoutLists(body));
				const list = none !== JSON.stringify(body);
				await route.fulfill(list ? { status: 200, contentType: 'application/json', body: none } : { response: res });
			});
			await page.goto(path, { waitUntil: 'commit' });
			held.release();
			await page.waitForTimeout(1500);

			const empty = page.locator('main .empty');
			// A screen with two lists has two empty states, so more than one title can match. The first title is checked.
			await expect(empty.locator('h2').first(), 'a title that names what belongs here').toBeVisible();
			if (!readOnly.has(`${role} ${path}`)) await expect(empty.locator('button, a').first(), 'one next step').toBeVisible();
			await noViolations(page);
		});
	}
}
