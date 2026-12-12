import { expect, test, type Browser } from '@playwright/test';
import { addDays, api, hotelToday, personPage } from './auto-helpers';
import { countActs, expectWithin, resetActs } from './budget';
import { expectCleanScreen } from './journey-checks';

// Revenue works on a tablet or laptop, so these journeys run at 744 wide.
const rita = (browser: Browser, baseURL: string | undefined) => personPage(browser, baseURL, 'rita@hotel.com', { width: 744, height: 900 });

test('R1: the pace check is Prices itself: the next 30 nights with price and rooms sold, with no click', async ({ browser, baseURL }) => {
	const { ctx, page } = await rita(browser, baseURL);
	try {
		await countActs(page);
		await page.goto('/');
		await expect(page).toHaveURL(/\/prices\/rates$/);
		await expect(page.getByRole('button', { name: /^Deluxe, .*₫\d+/ }).first()).toContainText(/\d+ of \d+ sold/);
		// the Prices tabs are grouped: Suggestions sits in the Automatic group, which is one tab away
		await expect(page.getByRole('navigation', { name: 'Prices' }).getByRole('tab', { name: 'Automatic' })).toBeVisible();
		await expectWithin(page, 0, 'R1');
		await expectCleanScreen(page, 'R1');
	} finally {
		await ctx.close();
	}
});

test('R4: a night is closed for sale from its panel in 3 actions and the grid says so', async ({ browser, baseURL }) => {
	const { ctx, page } = await rita(browser, baseURL);
	try {
		await page.goto('/prices/rates');
		const night = () => page.getByRole('button', { name: /^Deluxe, / }).last(); // the last night the grid shows (as many as fit)
		const set = async (closed: boolean) => {
			await night().click();
			const box = page.locator('#night-form').getByLabel('Closed for sale');
			if (closed) await box.check({ force: true });
			else await box.uncheck({ force: true });
			await page.getByRole('button', { name: /^Save / }).click();
			await expect(page.getByText(/^Price changed for /)).toBeVisible();
		};
		await countActs(page);
		await page.reload();
		await resetActs(page);
		await set(true);
		await expectWithin(page, 3, 'R4'); // the typing is free: the three clicks are the night, Closed for sale and Save
		await expect(night()).toHaveAccessibleName(/closed for sale/i);
		await expectCleanScreen(page, 'R4');
		await set(false); // put the night back on sale so the other specs find the hotel as they expect
		await expect(night()).not.toHaveAccessibleName(/closed for sale/i);
	} finally {
		await ctx.close();
	}
});

test('R5: a booking site that rejects the hotel shows on Prices with the one action that mends it', async ({ browser, baseURL }) => {
	const { ctx, page } = await rita(browser, baseURL);
	try {
		await page.goto('/prices/rates');
		const put = (enabled: boolean) => api(page, 'PUT', '/api/channel', { mode: 'direct', provider: 'agoda', externalHotelId: 'H1', baseUrl: 'https://ota.invalid/connect', secretSetting: 'E2E_CHANNEL_KEY', enabled });
		expect((await put(true)).status).toBe(200);
		const plans = (await api<{ id: string }[]>(page, 'GET', '/api/rate-plans')).body;
		expect((await api(page, 'PUT', '/api/channel/map', { ratePlanId: plans[0].id, externalRoomId: 'R1', externalRateId: 'P1' })).status).toBe(200);
		expect((await api(page, 'POST', '/api/channel/sync', {})).status).toBe(200);
		try {
			await countActs(page);
			await page.goto('/prices/rates');
			const row = page.getByRole('region', { name: 'Booking site' });
			await expect(row).toContainText('Needs you');
			await expect(row).toContainText('Your changes are waiting');
			await resetActs(page);
			await row.getByRole('link', { name: 'Fix sign-in details' }).click();
			await expect(page).toHaveURL(/\/setup\/channels/);
			await expectWithin(page, 1, 'R5');
			await expectCleanScreen(page, 'R5');
		} finally {
			expect((await put(false)).status).toBe(200);
		}
	} finally {
		await ctx.close();
	}
});

test('R6: a minimum stay of 2 nights is set on one night in 3 actions', async ({ browser, baseURL }) => {
	const { ctx, page } = await rita(browser, baseURL);
	try {
		await countActs(page);
		await page.goto('/prices/rates');
		const night = () => page.getByRole('button', { name: /^Deluxe, / }).nth(2);
		const box = () => page.getByLabel('Minimum stay (nights)', { exact: true });
		const set = async (n: string) => {
			await night().click();
			await box().fill(n);
			await page.getByRole('button', { name: /^Save / }).click();
			await expect(page.getByText(/^Price changed for/)).toBeVisible();
		};
		await resetActs(page);
		await set('2');
		await expectWithin(page, 3, 'R6');
		await night().click();
		await expect(box()).toHaveValue('2');
		await page.keyboard.press('Escape');
		await set('1'); // put the night back so the other specs find the hotel as they left it
		await expectCleanScreen(page, 'R6');
	} finally {
		await ctx.close();
	}
});

test('R8: three nights are closed for sale from the Set rates panel in 4 actions', async ({ browser, baseURL }) => {
	const { ctx, page } = await rita(browser, baseURL);
	try {
		await countActs(page);
		await page.goto('/prices/rates');
		const cell = (i: number) => page.getByRole('button', { name: /^Deluxe, / }).nth(i);
		await resetActs(page);
		await cell(1).dragTo(cell(3)); // one drag selects the block
		await page.getByRole('button', { name: 'Set rates' }).first().click();
		await page.locator('#set-form').getByLabel('Closed for sale').check({ force: true });
		await page.getByRole('button', { name: 'Save rates' }).click();
		await expect(page.getByText(/^Prices changed on 3 nights/)).toBeVisible();
		await expectWithin(page, 4, 'R8');
		for (const i of [1, 2, 3]) await expect(cell(i)).toHaveAccessibleName(/closed for sale/i);
		const today = await hotelToday(page);
		const grid = (await api<{ ratePlanId: string; roomType: string; days: { date: string; price: number; closed: boolean }[] }[]>(page, 'GET', `/api/price-grid?from=${today}&to=${addDays(today, 7)}`)).body;
		const changes = grid.filter((r) => r.roomType === 'Deluxe').flatMap((r) => r.days.filter((d) => d.closed).map((d) => ({ ratePlanId: r.ratePlanId, date: d.date, price: d.price, closed: false })));
		expect((await api(page, 'PUT', '/api/price-grid', { changes })).status).toBe(204); // reopen them for the other specs
		await expectCleanScreen(page, 'R8');
	} finally {
		await ctx.close();
	}
});

test('R7: the booking sites against the booking page: Yield rules says whether any night differs', async ({ browser, baseURL }) => {
	const { ctx, page } = await rita(browser, baseURL);
	try {
		await countActs(page);
		await page.goto('/prices/rates');
		await resetActs(page);
		await page.getByRole('navigation', { name: 'Prices' }).getByRole('tab', { name: 'Automatic' }).click();
		await page.getByRole('navigation', { name: 'Prices' }).getByRole('tab', { name: 'Yield rules' }).click();
		await expect(page.getByRole('link', { name: 'Check channel prices' })).toBeVisible();
		await expect(page.getByText('The booking sites show the same price as your booking page.')).toBeVisible();
		await expectWithin(page, 2, 'R7'); // Automatic group, then Yield rules
		await expectCleanScreen(page, 'R7');
	} finally {
		await ctx.close();
	}
});
