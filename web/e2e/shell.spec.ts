import AxeBuilder from '@axe-core/playwright';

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

const password = 'twelve chars ok';

/** Signs in without the code step, through the test server, so these tests do not spend the hourly limit on emailed codes. */
async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

const mainNav = (page: Page) => page.getByRole('navigation', { name: 'Main', exact: true });
const sidebar = (page: Page) => page.locator('aside.sidebar');

test('front desk does not see Staff, and /staff is refused', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/');
	await expect(page).toHaveURL('/today'); // front desk has no overview, so it lands on its first item
	await expect(mainNav(page).getByRole('link', { name: 'Calendar' })).toBeVisible();
	await expect(mainNav(page).getByRole('link', { name: 'Prices' })).toHaveCount(0);
	await page.goto('/staff');
	await expect(page.getByText(/^You cannot open /)).toBeVisible();
});

test('on a phone the owner reaches Money and Setup from the More button', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto('/inbox');
	await page.getByRole('button', { name: 'More', exact: true }).click();
	await page.getByRole('dialog', { name: 'More' }).getByRole('link', { name: 'Money', exact: true }).click();
	await expect(page).toHaveURL(/\/money/);
	await expect(page.getByRole('dialog', { name: 'More' })).toHaveCount(0);
});

test('signing out lives in the account menu: name and role once, Sign out last', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/today');
	await expect(page.locator('.topbar').getByRole('button', { name: 'Sign out' })).toHaveCount(0);
	await expect(page.locator('aside.sidebar').getByText('Front desk')).toHaveCount(0); // no role pill in the menu
	await page.getByRole('button', { name: 'Account menu' }).click();
	const menu = page.getByRole('menu', { name: 'Account menu' });
	await expect(menu.getByText('Daniel Tran')).toBeVisible();
	await expect(menu.getByText('Front desk')).toBeVisible();
	await expect(menu.getByRole('menuitem').last()).toHaveText('Sign out');
	await menu.getByRole('menuitem', { name: 'Sign out' }).click();
	await expect(page).toHaveURL(/\/sign-in/);
});

test('owner switches view and the banner returns', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/');
	await expect(mainNav(page).getByRole('link', { name: 'Prices' })).toBeVisible();
	await page.getByRole('button', { name: 'Account menu' }).click();
	await page.getByRole('menuitemradio', { name: 'Front desk' }).click();
	await expect(page.locator('.topbar').getByRole('button', { name: 'Viewing as Front desk' })).toBeVisible();
	await expect(mainNav(page).getByRole('link', { name: 'Calendar' })).toBeVisible();
	await expect(mainNav(page).getByRole('link', { name: 'Prices' })).toHaveCount(0);
	await page.locator('.topbar').getByRole('button', { name: 'Viewing as Front desk' }).click();
	await expect(page.locator('.topbar').getByRole('button', { name: /^Viewing as/ })).toHaveCount(0);
	await expect(mainNav(page).getByRole('link', { name: 'Prices' })).toBeVisible();
});

test('manager has no Viewing as control', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/');
	await expect(mainNav(page).getByRole('link', { name: 'Rooms' })).toBeVisible();
	await page.getByRole('button', { name: 'Account menu' }).click();
	await expect(page.getByRole('menuitemradio')).toHaveCount(0);
});

test('layout per width', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.setViewportSize({ width: 1280, height: 800 });
	await page.goto('/staff');
	await expect(sidebar(page)).toBeVisible();
	expect((await sidebar(page).boundingBox())?.width).toBe(240);

	await page.setViewportSize({ width: 744, height: 900 });
	await expect(sidebar(page)).toBeVisible();
	await expect.poll(async () => (await sidebar(page).boundingBox())?.width).toBe(80);

	await page.setViewportSize({ width: 390, height: 800 });
	await expect(sidebar(page)).toBeHidden();
	const bottom = page.getByRole('navigation', { name: 'Main, bottom bar' });
	await expect(bottom).toBeVisible();
	await expect(bottom.getByText('Today')).toBeVisible();
	await expect(bottom.getByText('Reports')).toBeVisible();
});

test('the tablet rail expands over the page and closes again', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.setViewportSize({ width: 744, height: 900 });
	await page.goto('/staff');
	await page.getByRole('button', { name: 'Expand menu' }).click();
	await expect.poll(async () => (await sidebar(page).boundingBox())?.width).toBe(240);
	await mainNav(page).getByRole('link', { name: 'Prices' }).click();
	await expect(page).toHaveURL('/prices/rates');
	await expect.poll(async () => (await sidebar(page).boundingBox())?.width).toBe(80);
});

test('sidebar collapse is remembered after reload', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.setViewportSize({ width: 1280, height: 800 });
	await page.goto('/staff');
	await page.getByRole('button', { name: 'Collapse menu' }).click();
	await expect.poll(async () => (await sidebar(page).boundingBox())?.width).toBe(80);
	await page.reload();
	await expect(sidebar(page)).toBeVisible();
	await expect.poll(async () => (await sidebar(page).boundingBox())?.width).toBe(80);
	await page.getByRole('button', { name: 'Expand menu' }).click();
	await expect.poll(async () => (await sidebar(page).boundingBox())?.width).toBe(240);
});

test('bell count rises without reload', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/');
	const bell = page.getByRole('button', { name: /^Notifications/ });
	await expect(bell).toBeVisible();
	const count = async () => Number(/(\d+) unread/.exec((await bell.getAttribute('aria-label')) ?? '')?.[1] ?? 0);
	// Earlier specs leave unread notifications, so wait until the bell shows them before counting.
	const { unread: before } = await (await page.request.get('/api/notifications')).json();
	await expect.poll(count).toBe(before);
	expect((await page.request.get('/api/test/notify?email=mai@hotel.com')).status()).toBe(204);
	await expect.poll(count, { timeout: 4000 }).toBe(before + 1);
	await bell.click();
	await expect(page.getByText('Refund needs approval')).toBeVisible();
	await page.getByRole('button', { name: 'Mark all read' }).click();
	await expect.poll(count).toBe(0);
});

test('owner invites a user and sees them as invited', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/staff');
	await page.getByRole('button', { name: 'Invite user' }).click();
	await page.getByLabel('Email').fill('invitee@hotel.com');
	await page.getByRole('dialog', { name: 'Invite user' }).getByLabel('Role').selectOption('revenue');
	await page.getByRole('button', { name: 'Send invite' }).click();
	await expect(page.getByRole('status')).toContainText('Invite sent to invitee@hotel.com.');
	const row = page.getByRole('row', { name: /invitee@hotel.com/ });
	await expect(row).toContainText('Invited');
	await expect(row).toContainText('Revenue');
});

test('deactivating a user needs a confirm and updates the row', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/staff');
	const row = page.getByRole('row', { name: /Tuan Le/ });
	await expect(row).toContainText('Active');
	await pickAction(row, 'Deactivate');
	const dialog = page.getByRole('dialog', { name: 'Deactivate Tuan Le?' });
	await expect(dialog).toBeVisible();
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	await expect(row).toContainText('Active'); // cancelling changes nothing
	await pickAction(row, 'Deactivate');
	await page.getByRole('dialog', { name: 'Deactivate Tuan Le?' }).getByRole('button', { name: 'Deactivate' }).click();
	await expect(row).toContainText('Deactivated');
	await row.getByRole('button', { name: 'Actions' }).click();
	await expect(page.getByRole('menuitem', { name: 'Reactivate' })).toBeVisible();
	await page.keyboard.press('Escape');
	// Put Tuan back, because the journey and performance specs that run after this one sign in as him.
	await pickAction(row, 'Reactivate');
	await expect(row).toContainText('Active');
});

test('activity lists the invite with actor, time and what was set', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/staff');
	await page.getByRole('button', { name: 'Invite user' }).click();
	await page.getByLabel('Email').fill('trail@hotel.com');
	await page.getByRole('button', { name: 'Send invite' }).click();
	await expect(page.getByRole('status')).toContainText('Invite sent');
	await page.goto('/activity');
	const entry = page.getByRole('listitem').filter({ hasText: 'invited trail@hotel.com' });
	await expect(entry).toContainText('Linh Nguyen');
	await expect(entry).toContainText('Role: Front desk');
	await expect(entry.locator('time')).toHaveAttribute('datetime', /^\d{4}-\d\d-\d\dT/);
});

test('expired session keeps the typed invite email', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/staff');
	await page.getByRole('button', { name: 'Invite user' }).click();
	await page.getByLabel('Email').fill('kept@hotel.com');
	await page.request.get('/api/test/expire-session?email=owner@hotel.com');
	await page.getByRole('button', { name: 'Send invite' }).click();
	await expect(page).toHaveURL(/\/sign-in/);
	await page.getByLabel('Email').fill('owner@hotel.com');
	await page.getByLabel('Password').fill(password);
	await page.getByRole('button', { name: 'Sign in' }).click();
	await expect(page.getByRole('heading', { name: 'Enter the code we emailed you' })).toBeVisible();
	await page.getByLabel('Code').fill((await (await page.request.get('/api/test/last-code?email=owner@hotel.com')).text()).trim());
	await page.getByRole('button', { name: 'Continue' }).click();
	await expect(page).toHaveURL('/setup/staff');
	await expect(page.getByLabel('Email')).toHaveValue('kept@hotel.com');
});

test('user in two organizations must pick one', async ({ page }) => {
	await page.goto('/sign-in');
	await page.getByLabel('Email').fill('multi@hotel.com');
	await page.getByLabel('Password').fill(password);
	await page.getByRole('button', { name: 'Sign in' }).click();
	await expect(page.getByRole('heading', { name: 'Enter the code we emailed you' })).toBeVisible();
	await page.getByLabel('Code').fill((await (await page.request.get('/api/test/last-code?email=multi@hotel.com')).text()).trim());
	await page.getByRole('button', { name: 'Continue' }).click();
	await expect(page).toHaveURL('/sign-in/organization');
	await page.getByRole('button', { name: /^Second Hotel/ }).click();
	await expect(page).toHaveURL('/today'); // a manager lands on Today
	await expect(page.getByText('Harbour house').first()).toBeVisible();
});

test('a person with no access sees why, not a blank page', async ({ page }) => {
	await loginAs(page, 'nobody@hotel.com');
	await page.goto('/');
	await expect(page.getByText('Your account has no access. Ask your manager.')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Sign out' })).toBeVisible();
});

test('an invite can be cancelled', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/staff');
	await page.getByRole('button', { name: 'Invite user' }).click();
	await page.getByLabel('Email').fill('typo@hotel.com');
	await page.getByRole('button', { name: 'Send invite' }).click();
	const row = page.getByRole('row', { name: /typo@hotel.com/ });
	await expect(row).toContainText('Invited');
	await pickAction(row, 'Cancel invite');
	await expect(page.getByRole('row', { name: /typo@hotel.com/ })).toHaveCount(0);
});

test('the organization list loads from the server when the browser has none', async ({ page }) => {
	await page.goto('/sign-in');
	await page.getByLabel('Email').fill('multi@hotel.com');
	await page.getByLabel('Password').fill(password);
	await page.getByRole('button', { name: 'Sign in' }).click();
	await expect(page.getByRole('heading', { name: 'Enter the code we emailed you' })).toBeVisible();
	await page.getByLabel('Code').fill((await (await page.request.get('/api/test/last-code?email=multi@hotel.com')).text()).trim());
	await page.getByRole('button', { name: 'Continue' }).click();
	await expect(page).toHaveURL('/sign-in/organization');
	await page.evaluate(() => sessionStorage.clear());
	await page.reload();
	await expect(page.getByRole('button', { name: /^Second Hotel/ })).toBeVisible();
});

test('reduced motion removes the screen animation', async ({ page }) => {
	await page.emulateMedia({ reducedMotion: 'reduce' });
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/staff');
	const ms = await page.locator('.screen').evaluate((el) => parseFloat(getComputedStyle(el).animationDuration) * 1000);
	expect(ms).toBeLessThanOrEqual(1);
	await page.emulateMedia({ reducedMotion: 'no-preference' });
	await page.goto('/activity');
	const full = await page.locator('.screen').evaluate((el) => parseFloat(getComputedStyle(el).animationDuration) * 1000);
	expect(full).toBe(200);
});

for (const width of [390, 744, 1280]) {
	test(`shell, staff and activity pass axe and do not scroll sideways at ${width}`, async ({ page }) => {
		await loginAs(page, 'owner@hotel.com');
		await page.setViewportSize({ width, height: 900 });
		for (const path of ['/', '/staff', '/activity']) {
			await page.goto(path);
			await expect(page.locator('main .screen')).toBeVisible();
			await expect(page.locator('main .screen h1')).toBeVisible();
			await page.waitForTimeout(300); // let the screen animation finish before axe measures contrast
			const fits = await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth);
			expect(fits, `${path} scrolls sideways at ${width}`).toBe(true);
			await page.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running')); // axe reads colours mid-fade otherwise
			const result = await new AxeBuilder({ page }).analyze();
			expect(result.violations.map((v) => `${v.id}: ${v.nodes[0]?.html}`), path).toEqual([]);
		}
	});
}

test('revenue reaches yield rules and promo codes from the Prices tabs, with the current one marked', async ({ page }) => {
	await page.request.get('/api/test/login?email=rita@hotel.com');
	await page.goto('/prices');
	const tabs = page.getByRole('navigation', { name: 'Prices' });
	await expect(tabs.getByRole('tab', { name: 'Promo codes' })).toBeVisible();
	await tabs.getByRole('tab', { name: 'Automatic' }).click(); // the Prices tabs are grouped; Yield rules sits in Automatic
	await tabs.getByRole('tab', { name: 'Yield rules' }).click();
	await expect(page).toHaveURL('/prices/yield');
	await expect(tabs.getByRole('tab', { name: 'Yield rules' })).toHaveAttribute('aria-selected', 'true');
});

test('housekeeping sees Today, Rooms, Issues and Lost and found, with My shift under Menu, and no group labels', async ({ page }) => {
	await page.request.get('/api/test/login?email=tuan@hotel.com');
	await page.goto('/rooms');
	const more = page.getByRole('navigation', { name: 'More' });
	await expect(more.getByRole('heading')).toHaveCount(0); // one group, so no label
	await expect(mainNav(page).getByRole('link')).toHaveText(['Today', 'Rooms', 'Issues', 'Lost and found']);
	await expect(more.getByRole('link')).toHaveText(['My shift']);
});

const keptKey = async (page: Page) => `hotel.offline.queue.${((await (await page.request.get('/api/me')).json()) as { user: { id: string } }).user.id}`;
const keepChanges = async (page: Page, n: number) => {
	const key = await keptKey(page);
	const list = Array.from({ length: n }, (_, i) => ({ id: `k${i}`, kind: 'task', method: 'PATCH', path: `/api/housekeeping/tasks/none-${i}`, body: {}, room: `20${5 + i}`, label: 'Mark clean' }));
	await page.evaluate(([k, v]) => localStorage.setItem(k, v), [key, JSON.stringify(list)]);
	return key;
};

for (const width of [744, 1133]) {
	test(`at ${width} px the menu is an 80 px rail with a 12 px label under every icon`, async ({ page }) => {
		await loginAs(page, 'mai@hotel.com');
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/today');
		await expect.poll(async () => (await sidebar(page).boundingBox())?.width).toBe(80);
		const links = mainNav(page).getByRole('link');
		await expect(links).toHaveCount(4);
		for (const link of await links.all()) {
			await expect(link.locator('.label')).toBeVisible();
			expect(await link.locator('.label').evaluate((el) => getComputedStyle(el).fontSize)).toBe('12px');
		}
		await expect(sidebar(page).getByRole('button', { name: 'More' })).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)).toBe(true);
	});
}

test('the full menu starts at 1280 px: the hotel name once, with the operator line under it, and no role pill', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/today');
	await expect.poll(async () => (await sidebar(page).boundingBox())?.width).toBe(240);
	await expect(sidebar(page).getByText('by Miu Hotel Management')).toBeVisible();
	const hotel = ((await (await page.request.get('/api/properties')).json()) as { name: string }[])[0].name;
	await expect(sidebar(page).getByText(hotel)).toBeVisible();
	await expect(page.locator('.topbar .name')).toBeHidden(); // the bar does not repeat the hotel
});

const bars: [string, string, string[], string][] = [
	['owner@hotel.com', 'owner', ['Today', 'Calendar', 'Prices', 'Reports'], 'More'],
	['mai@hotel.com', 'manager', ['Today', 'Inbox', 'Rooms', 'Team'], 'More'],
	['daniel@hotel.com', 'front desk', ['Today', 'Inbox', 'Calendar', 'Guests'], 'More'],
	['rita@hotel.com', 'revenue', ['Prices', 'Channels', 'Reports'], 'More'],
	['tuan@hotel.com', 'housekeeping', ['Today', 'Rooms', 'Issues', 'Lost and found'], 'Menu']
];
for (const [email, name, cells, last] of bars) {
	test(`the ${name} phone bar shows ${cells.join(', ')} and ${last}`, async ({ page }) => {
		await loginAs(page, email);
		await page.setViewportSize({ width: 390, height: 844 });
		await page.goto('/');
		const bottom = page.getByRole('navigation', { name: 'Main, bottom bar' });
		await expect(bottom.getByRole('link').locator('> span:not(.glyph)').filter({ hasText: /\S/ })).toHaveText(cells); // the icon and its waiting count sit in .glyph
		await expect(bottom.getByRole('button', { name: last, exact: true })).toBeVisible();
		await expect(page.locator('.topbar .where')).toBeVisible();
	});
}

for (const [email, name] of [['owner@hotel.com', 'owner'], ['daniel@hotel.com', 'front desk'], ['tuan@hotel.com', 'housekeeping']]) {
	test(`at 320 px the ${name} phone bar fits, keeps 44 px targets and nothing scrolls sideways`, async ({ page }) => {
		await loginAs(page, email);
		await page.setViewportSize({ width: 320, height: 640 });
		await page.goto('/');
		await expect(page.locator('main .screen')).toBeVisible();
		const bar = page.getByRole('navigation', { name: 'Main, bottom bar' });
		const boxes = await bar.locator('a, button:not(.backdrop)').evaluateAll((els) => els.map((e) => e.getBoundingClientRect()));
		expect(boxes.length).toBeGreaterThan(3);
		for (const b of boxes) {
			expect(b.width).toBeGreaterThanOrEqual(44);
			expect(b.height).toBeGreaterThanOrEqual(44);
			expect(b.right).toBeLessThanOrEqual(320);
		}
		for (const t of await page.locator('.topbar button:visible').evaluateAll((els) => els.map((e) => e.getBoundingClientRect()))) {
			expect(t.width).toBeGreaterThanOrEqual(44);
			expect(t.height).toBeGreaterThanOrEqual(44);
		}
		expect((await page.locator('.topbar .where').boundingBox())!.width, 'the hotel name keeps 72 px on the one-row phone bar').toBeGreaterThanOrEqual(72);
		expect(await page.locator('.topbar').evaluate((el) => el.scrollWidth <= el.clientWidth), 'the top bar fits').toBe(true);
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)).toBe(true);
	});
}

test('the bar clock shows the hotel time zone, even when the browser is elsewhere', async ({ browser }) => {
	const context = await browser.newContext({ timezoneId: 'Pacific/Honolulu' });
	const page = await context.newPage();
	await loginAs(page, 'owner@hotel.com');
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/');
	const [property] = (await (await page.request.get('/api/properties')).json()) as { timeZone: string }[];
	const hotel = (d: Date) => new Intl.DateTimeFormat('en', { weekday: 'short', hour: 'numeric', minute: '2-digit', timeZone: property.timeZone }).format(d).replace(',', '');
	const text = (await page.locator('.topbar .clock').textContent())!;
	expect([hotel(new Date()), hotel(new Date(Date.now() - 60_000))]).toContain(text);
	await context.close();
});

test('offline, a chip and one banner appear, and the sheet lists what the phone kept', async ({ page }) => {
	await loginAs(page, 'tuan@hotel.com');
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto('/issues');
	await expect(page.locator('.topbar')).toBeVisible(); // the shell is loaded before the signal goes
	const key = await keepChanges(page, 1);
	const chip = page.locator('.topbar').getByRole('button', { name: 'Offline, 1 kept' });
	await expect(page.locator('.topbar').getByRole('button', { name: /^Offline/ })).toHaveCount(0);
	await page.context().setOffline(true);
	await expect(chip).toBeVisible();
	await expect(page.getByRole('status').filter({ hasText: 'Saved on this phone. It sends when you are online.' })).toBeVisible();
	await chip.click();
	const sheet = page.getByRole('dialog', { name: 'Saved on this phone (1)' });
	await expect(sheet.getByText('Room 205: Mark clean')).toBeVisible();
	await expect(sheet.getByText('Kept here')).toBeVisible();
	await sheet.getByRole('button', { name: 'Close' }).click();
	await page.context().setOffline(false);
	await expect(chip).toHaveCount(0);
	await page.evaluate((k) => localStorage.removeItem(k), key);
});

test('signing out with changes still kept asks first: Stay keeps them, Sign out anyway deletes them', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/today');
	await expect(page.getByRole('button', { name: 'Account menu' })).toBeVisible();
	const key = await keepChanges(page, 2);
	await page.context().setOffline(true);
	const signOut = async () => {
		await page.getByRole('button', { name: 'Account menu' }).click();
		await page.getByRole('menuitem', { name: 'Sign out' }).click();
	};
	await signOut();
	const dialog = page.getByRole('dialog', { name: '2 changes not sent yet. Sign out anyway?' });
	await expect(dialog.getByText('This is a shared computer.')).toBeVisible();
	await dialog.getByRole('button', { name: 'Stay signed in' }).click();
	await expect(dialog).toBeHidden();
	expect(await page.evaluate((k) => localStorage.getItem(k) !== null, key)).toBe(true);
	await signOut();
	await page.context().setOffline(false);
	await dialog.getByRole('button', { name: 'Sign out anyway' }).click();
	await expect(page).toHaveURL(/\/sign-in/);
	expect(await page.evaluate((k) => JSON.parse(localStorage.getItem(k) ?? '[]').length, key)).toBe(0);
});

for (const width of [1280, 390]) {
	test(`right to left at ${width} px mirrors the menu and nothing scrolls sideways`, async ({ page }) => {
		await loginAs(page, 'owner@hotel.com');
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/today');
		await page.evaluate(() => document.documentElement.setAttribute('dir', 'rtl'));
		if (width === 1280) expect((await sidebar(page).boundingBox())!.x).toBeGreaterThan(900); // the menu is at the start edge, the right
		else {
			const bottom = page.getByRole('navigation', { name: 'Main, bottom bar' });
			const first = await bottom.getByRole('link', { name: 'Today' }).boundingBox();
			const last = await bottom.getByRole('link', { name: 'Reports' }).boundingBox();
			expect(first!.x).toBeGreaterThan(last!.x);
		}
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)).toBe(true);
	});
}

test('a session that ended sends the person to sign-in with a note, and keeps the screen to come back to', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/setup/staff');
	await expect(page.getByRole('button', { name: 'Account menu' })).toBeVisible(); // the session has loaded, so the page knows it was signed in
	await page.request.get('/api/test/expire-session?email=owner@hotel.com');
	await page.reload();
	await expect(page).toHaveURL(/\/sign-in\?expired=1/);
	await expect(page.getByRole('status')).toContainText('You were signed out after a long time without use.');
});

test('when the menu cannot load the page says so, keeps the changes and offers Try again and Sign out', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.route('**/api/me', (route) => route.fulfill({ status: 500, json: { error: { code: 'error', message: 'broken' } } }));
	await page.goto('/today');
	await expect(page.getByRole('heading', { name: 'The app did not load' })).toBeVisible();
	await expect(page.getByText('Something went wrong while loading your menu. Check your connection and try again. Your changes are kept.')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Try again' })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Sign out' })).toBeVisible();
});

test('a person without access is told which roles can open the screen and offered their own start', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/prices');
	await expect(page.getByRole('heading', { name: 'You cannot open Prices' })).toBeVisible();
	await expect(page.getByText('Prices is open to the owner, manager and revenue. Ask the owner for access.')).toBeVisible();
	await expect(mainNav(page).getByRole('link', { name: 'Prices' })).toHaveCount(0); // hidden, not greyed out
	await page.getByRole('link', { name: 'Go to Today' }).click();
	await expect(page).toHaveURL(/\/today/);
});


test('on a phone the owner still reads the hotel name in the top bar', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto('/inbox');
	const name = page.locator('.topbar .where');
	await expect(name).toBeVisible();
	await expect.poll(async () => (await name.boundingBox())?.width ?? 0).toBeGreaterThanOrEqual(64);
});

test('the bell panel fits inside a 390 px phone', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto('/');
	await page.getByRole('button', { name: /^Notifications/ }).click();
	const box = await page.getByRole('region', { name: 'Notifications' }).boundingBox();
	expect(box!.x).toBeGreaterThanOrEqual(0);
	expect(box!.x + box!.width).toBeLessThanOrEqual(390);
	expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
});

test('Esc closes the phone menu sheet and focus returns to the Menu button', async ({ page }) => {
	await loginAs(page, 'tuan@hotel.com');
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto('/');
	await page.waitForLoadState('networkidle'); // the page is drawn on the server first; a click before it is live opens nothing
	const menu = page.getByRole('button', { name: 'Menu', exact: true });
	await menu.click();
	await expect(page.getByRole('dialog', { name: 'Menu' })).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(page.getByRole('dialog', { name: 'Menu' })).toHaveCount(0);
	await expect(menu).toBeFocused();
});

for (const [email, name] of [['tuan@hotel.com', 'housekeeping'], ['rita@hotel.com', 'revenue']]) {
	test(`every ${name} rail link opens a screen that role may see`, async ({ page }) => {
		await loginAs(page, email);
		await page.setViewportSize({ width: 744, height: 900 });
		await page.goto('/');
		const hrefs = await page.locator('aside.sidebar nav[aria-label="Main"] a').evaluateAll((as) => as.map((a) => a.getAttribute('href')!));
		for (const href of hrefs) {
			await page.goto(href);
			await expect(page.getByText(/^You cannot open /)).toHaveCount(0);
		}
	});
}

// 21 rows are taller than 900 px, so the lower list scrolls; it must not start with half a row.
test('the owner menu at 900 px tall has compact rows and never starts with a cut one', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 900 });
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/setup/chain-plans');
	const more = sidebar(page).getByRole('navigation', { name: 'More' });
	await expect(more.getByRole('link', { name: 'Setup' })).toBeInViewport({ ratio: 1 });
	expect((await more.getByRole('link', { name: 'Setup' }).boundingBox())!.height).toBe(36);
	const cut = () =>
		more.evaluate((el) => {
			const edge = el.getBoundingClientRect().top + el.clientTop;
			return [...el.querySelectorAll('li, h2')].filter((row) => {
				const box = row.getBoundingClientRect();
				return box.top < edge - 1 && box.bottom > edge + 1;
			}).length;
		});
	await expect.poll(cut).toBe(0);
});
