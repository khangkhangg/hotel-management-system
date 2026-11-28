import { expect, test, type Browser } from '@playwright/test';
import { api, personPage } from './auto-helpers';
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
		await expect(page.getByRole('navigation', { name: 'Prices' }).getByRole('button', { name: 'Suggestions' })).toBeVisible();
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
		const night = () => page.getByRole('button', { name: /^Deluxe, / }).nth(6); // the last of the 7 nights a tablet shows
		const set = async (closed: boolean) => {
			await night().click();
			const box = page.getByLabel('Closed for sale');
			if (closed) await box.check();
			else await box.uncheck();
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

test('R7: the booking sites against the booking page: Yield rules says whether any night differs', async ({ browser, baseURL }) => {
	const { ctx, page } = await rita(browser, baseURL);
	try {
		await countActs(page);
		await page.goto('/prices/rates');
		await resetActs(page);
		await page.getByRole('navigation', { name: 'Prices' }).getByRole('button', { name: 'Yield rules' }).click();
		await expect(page.getByRole('heading', { name: 'Prices on the booking sites' })).toBeVisible();
		await expect(page.getByText('The booking sites show the same price as your booking page.')).toBeVisible();
		await expectWithin(page, 1, 'R7');
		await expectCleanScreen(page, 'R7');
	} finally {
		await ctx.close();
	}
});
