import { expect, test, type Page } from '@playwright/test';
import { itemsFor, roles, tabsFor } from '../src/lib/nav.ts';

const login: Record<string, string> = {
	owner: 'owner@hotel.com',
	manager: 'mai@hotel.com',
	front_desk: 'daniel@hotel.com',
	housekeeping: 'tuan@hotel.com',
	revenue: 'rita@hotel.com', kitchen: 'kitchen@hotel.com'
};
const signIn = (page: Page, role: string) => page.request.get(`/api/test/login?email=${login[role]}`);

for (const role of roles) {
	test(`${role} has at most five items in the main menu, and they are the ones nav.ts lists`, async ({ page }) => {
		await signIn(page, role);
		await page.goto(itemsFor(role)[0].href);
		const links = page.getByRole('navigation', { name: 'Main', exact: true }).getByRole('link');
		await expect(links).toHaveCount(itemsFor(role).length);
		expect(itemsFor(role).length).toBeLessThanOrEqual(5);
		// The link's name also carries what waits behind it, like "Inbox 2", so the label is read on its own.
		await expect(links.locator('.label')).toHaveText(itemsFor(role).map((i) => i.label));
	});
}

const moved: [string, string, string][] = [
	['owner', '/rates/grid', '/prices/rates'],
	['owner', '/prices/grid', '/prices/rates'],
	['owner', '/rates/grid?view=suggestions', '/prices/suggestions'],
	['owner', '/rates', '/prices/rates'],
	['owner', '/rate-plans', '/prices/plans'],
	['owner', '/pricing', '/prices/suggestions'],
	['owner', '/yield', '/prices/yield'],
	['owner', '/promo-codes', '/prices/promo-codes'],
	['owner', '/prices', '/prices/rates'],
	['owner', '/payments', '/money/payments'],
	['owner', '/end-of-day', '/money/end-of-day'],
	['owner', '/payouts', '/money/payouts'],
	['owner', '/reports', '/money/reports'],
	['owner', '/money', '/money/payments'],
	['owner', '/staff', '/setup/staff'],
	['owner', '/activity', '/setup/activity'],
	['owner', '/booking-site', '/setup/booking-site'],
	['owner', '/site-content', '/setup/site-content'],
	['owner', '/branding', '/setup/branding'],
	['owner', '/channels', '/setup/channels'],
	['revenue', '/sync-log', '/setup/sync-log'],
	['owner', '/settings/automations', '/setup/automations'],
	['owner', '/chain-plans', '/setup/chain-plans']
];
for (const [role, from, to] of moved) {
	test(`${from} opens ${to}`, async ({ page }) => {
		await signIn(page, role);
		await page.goto(from);
		await expect(page).toHaveURL(to);
		await expect(page.getByText(/^You cannot open /)).toHaveCount(0);
	});
}

test('Setup shows progress, a done or not done state per row, and a link to each screen', async ({ page }) => {
	await signIn(page, 'owner');
	await page.goto('/setup');
	await expect(page.getByRole('heading', { name: 'Setup', level: 1 })).toBeVisible();
	await expect(page.getByRole('progressbar')).toBeVisible();
	await expect(page.getByText(/^\d+ of 10 required steps done\./)).toBeVisible();
	const rows = page.getByRole('main').getByRole('listitem').filter({ has: page.getByRole('link') });
	await expect(rows).toHaveCount(11);
	for (const row of await rows.all()) await expect(row.getByText(/^(Done|Not done)$/)).toBeVisible();
	await rows.filter({ has: page.getByRole('button', { name: 'Staff', exact: true }) }).getByRole('link').click();
	await expect(page).toHaveURL('/setup/staff');
});

test('a manager sees only the checklist rows it can open', async ({ page }) => {
	await signIn(page, 'manager');
	await page.goto('/setup');
	await expect(page.getByText(/^\d+ of 4 done$/)).toBeVisible();
	await expect(page.getByText('Payment methods', { exact: true })).toHaveCount(0);
});

test('revenue lands on its first Setup tab, not the checklist', async ({ page }) => {
	await signIn(page, 'revenue');
	await page.goto('/setup');
	await expect(page).toHaveURL('/setup/channels');
	await expect(page.getByRole('navigation', { name: 'Setup' }).getByRole('tab')).toHaveText(['Channels', 'Sync log', 'Chain plans']);
});

test('owner and manager open the sync log from the Setup tabs', async ({ page }) => {
	for (const role of ['owner', 'manager'] as const) {
		await signIn(page, role);
		await page.goto('/setup/channels');
		await page.getByRole('navigation', { name: 'Setup' }).getByRole('tab', { name: 'Sync log' }).click();
		await expect(page).toHaveURL('/setup/sync-log');
		await expect(page.getByRole('heading', { name: 'Sync log', level: 1 })).toBeVisible();
	}
});

test('Prices tabs switch screens and mark the open one',async ({ page }) => {
	await signIn(page, 'owner');
	await page.goto('/prices');
	const bar = page.getByRole('navigation', { name: 'Prices' });
	await expect(bar.getByRole('tab')).toHaveText(['Set prices', 'Automatic', 'Results', 'Rates', 'Rate plans', 'Promo codes']); // groups, then the screens of the open group
	for (const [group, label, url] of [['Set prices', 'Rates', '/prices/rates'], ['Set prices', 'Rate plans', '/prices/plans'], ['Automatic', 'Suggestions', '/prices/suggestions'], ['Automatic', 'Yield rules', '/prices/yield'], ['Set prices', 'Promo codes', '/prices/promo-codes'], ['Results', 'Channels and sales', '/prices/sales'], ['Results', 'Revenue sources', '/prices/sources']]) {
		if (!(await bar.getByRole('tab', { name: label }).count())) await bar.getByRole('tab', { name: group }).click();
		await bar.getByRole('tab', { name: label }).click();
		await expect(page).toHaveURL(url);
		await expect(bar.getByRole('tab', { name: label })).toHaveAttribute('aria-selected', 'true');
	}
});

test('Money tabs follow the role: front desk has three, owner has six', async ({ page }) => {
	await signIn(page, 'front_desk');
	await page.goto('/money');
	const bar = page.getByRole('navigation', { name: 'Money' });
	// The Statements tab appears once a long stay exists, which earlier specs may have booked.
	const monthly = expect(bar.getByRole('tab').filter({ hasNotText: 'Statements' }));
	await monthly.toHaveText(['Payments', 'End of day', 'Invoices']);
	await bar.getByRole('tab', { name: 'End of day' }).click();
	await expect(page).toHaveURL('/money/end-of-day');
	await page.goto('/money/payouts');
	await expect(page.getByText(/^You cannot open /)).toBeVisible();
	await signIn(page, 'owner');
	await page.goto('/money');
	await monthly.toHaveText(['Payments', 'End of day', 'Invoices', 'Payouts', 'Reports', 'Profit']);
});

test('the bare Money address opens the first tab with its content', async ({ page }) => {
	await signIn(page, 'owner');
	await page.goto('/money');
	await expect(page).toHaveURL('/money/payments');
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
});

test('a count badge on the phone bottom bar does not make the bar taller', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	const open = async (count: number) => {
		await page.route(/\/api\/suggestions$/, (r) => r.fulfill({ json: Array.from({ length: count }, () => ({ risk: 'check' })) }));
		await signIn(page, 'owner');
		await page.goto('/today');
		return (await page.getByRole('navigation', { name: 'Main, bottom bar' }).boundingBox())!.height;
	};
	const plain = await open(0);
	await page.unrouteAll();
	expect(await open(12)).toBe(plain);
});

for (const width of [390, 320]) {
	test(`the Money tabs fit a ${width} px phone as one picker row`, async ({ page }) => {
		await page.setViewportSize({ width, height: 844 });
		await signIn(page, 'owner');
		await page.goto('/money/payments');
		const bar = page.getByRole('navigation', { name: 'Money' });
		await expect(bar.getByRole('combobox', { name: 'Money' }).locator('option').filter({ hasNotText: 'Statements' })).toHaveCount(tabsFor('owner', '/money').length); // one picker row, no wrapped links
		expect(await bar.evaluate((n) => n.scrollWidth <= n.clientWidth)).toBe(true);
	});
}
