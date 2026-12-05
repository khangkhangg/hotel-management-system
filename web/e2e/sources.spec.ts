import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { api, hotelToday, loginAs } from './auto-helpers.ts';

// A page that is still fading in fails the contrast check, so the pages here do not animate.
test.use({ reducedMotion: 'reduce' });

/** Books one stay that starts today from a source, so the sales screens have something to add up. */
async function sell(page: Page, guest: string, source: string) {
	const types = (await api<{ id: string }[]>(page, 'GET', '/api/room-types')).body;
	const plans = (await api<{ id: string; roomTypeId: string; name: string }[]>(page, 'GET', '/api/rate-plans')).body;
	const plan = plans.find((p) => p.roomTypeId === types[0].id && !/chain/i.test(p.name)) ?? plans[0];
	const from = await hotelToday(page);
	const to = new Date(Date.parse(from) + 86_400_000).toISOString().slice(0, 10);
	const r = await api(page, 'POST', '/api/reservations', {
		source,
		guest: { name: guest, email: `${guest.toLowerCase().replace(/\W+/g, '.')}@example.com`, phone: '+84 90 000 0000' },
		rooms: [{ roomTypeId: types[0].id, ratePlanId: plan.id, from, to, adults: 2, children: 0 }]
	});
	expect(r.status).toBe(201);
}

test('an owner reads revenue by source, changes the period and opens a source', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await sell(page, 'Source Web', 'website');
	await sell(page, 'Source Booking', 'booking_com');
	await page.goto('/prices/sources');
	await expect(page.getByRole('heading', { name: 'Revenue sources', level: 1 })).toBeVisible();
	await expect(page.getByRole('tab', { name: 'Revenue sources' })).toHaveAttribute('aria-selected', 'true');

	const table = page.getByRole('table', { name: /^Sources/ });
	await expect(table.getByRole('row', { name: /Own website/ })).toBeVisible();
	await expect(table.getByRole('row', { name: /Booking.com/ })).toBeVisible();
	await expect(table.getByRole('row', { name: /^Total/ })).toContainText('100%');

	// The chart names its lines. Checked on three months, because This month has one point on the 1st.
	await expect(page.getByRole('group', { name: 'Share of revenue by month' })).toBeVisible();

	// No period is chosen at first: the last three months show, and the control picks nothing.
	const period = page.getByRole('group', { name: 'Period', exact: true });
	await expect(period.getByRole('button', { pressed: true })).toHaveCount(0);
	await period.getByRole('button', { name: 'Month' }).click();
	await expect(period.getByRole('button', { name: 'Month', pressed: true })).toBeVisible();
	await page.getByRole('group', { name: 'Compare with' }).getByRole('button', { name: 'Previous' }).click();
	await expect(page.getByText(/Compared with/)).toBeVisible();

	await table.getByRole('button', { name: /Details Booking.com/ }).click();
	const panel = page.getByRole('dialog', { name: 'Booking.com' });
	await expect(panel).toContainText('Average per night');
	await expect(panel.getByRole('link', { name: 'See on Channels and sales' })).toBeVisible();
	expect(await new AxeBuilder({ page }).analyze().then((r) => r.violations)).toEqual([]);
});

test('the channels screen adds revenue, share and nights, and a trend by month', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/prices/sales');
	await expect(page.getByRole('heading', { name: 'Trend over months' })).toBeVisible();
	await expect(page.getByRole('heading', { name: 'Sales by channel and seller' })).toBeVisible();
	await page.getByRole('group', { name: 'Period', exact: true }).getByRole('button', { name: 'Quarter' }).click();
	await expect(page.getByRole('table', { name: 'Trend over months' })).toBeVisible();
	expect(await new AxeBuilder({ page }).analyze().then((r) => r.violations)).toEqual([]);
});

test('front desk and revenue do not get the sources tab, and the screen refuses them', async ({ page }) => {
	for (const email of ['daniel@hotel.com', 'rita@hotel.com']) {
		await loginAs(page, email);
		await page.goto('/prices/sources');
		await expect(page.getByText(/^You cannot open /)).toBeVisible();
		await expect(page.getByRole('heading', { name: 'Revenue sources', level: 1, exact: true })).toHaveCount(0);
	}
});

for (const path of ['/prices/sources', '/prices/sales']) {
	for (const width of [375, 744]) {
		test(`${path} does not scroll sideways at ${width}px`, async ({ page }) => {
			await page.setViewportSize({ width, height: 900 });
			await loginAs(page, 'owner@hotel.com');
			await page.goto(path);
			await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
			await page.waitForLoadState('networkidle');
			expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
		});
	}
}
