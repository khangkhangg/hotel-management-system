import { expect, test } from '@playwright/test';
import { addDays, api, hotelToday, loginAs, personPage } from './auto-helpers.ts';

const nextMonday = (today: string) => addDays(today, 7 - ((new Date(today + 'T00:00:00Z').getUTCDay() + 6) % 7));

const made: string[] = [];
test.afterEach(async ({ page }) => {
	// the demo is shared with other specs, so the shifts made here go away again
	await loginAs(page, 'owner@hotel.com');
	for (const id of made.splice(0)) expect([200, 204]).toContain((await api(page, 'DELETE', `/api/schedule/shifts/${id}`)).status);
});

test('a declined leave request needs a reason, and the person sees it on their phone', async ({ page, browser, baseURL }) => {
	await loginAs(page, 'owner@hotel.com');
	const day = addDays(nextMonday(await hotelToday(page)), 2);
	const tuan = await personPage(browser, baseURL, 'tuan@hotel.com');
	expect((await api(tuan.page, 'POST', '/api/schedule/leave', { firstDay: day, lastDay: day, note: 'Family' })).status).toBe(201);
	await page.goto('/team/time-off');
	await page.getByRole('button', { name: /Tuan Le/ }).first().click();
	const panel = page.getByRole('dialog', { name: /Tuan Le, leave/ });
	await panel.getByRole('button', { name: 'Decline' }).click();
	await expect(panel.getByText('Say why you decline, so Tuan knows.')).toBeVisible();
	await panel.getByLabel(/Reason for declining/).fill('Two people are already off that day');
	await panel.getByRole('button', { name: 'Decline' }).click();
	await expect(page.getByText("Tuan Le's leave is declined.")).toBeVisible();
	await tuan.page.goto('/shift');
	await tuan.page.getByText('Next 7 days').first().click();
	await expect(tuan.page.getByText('Reason: Two people are already off that day')).toBeVisible();
	await tuan.ctx.close();
});

test('the Next 7 days tab on a phone shows the week a manager published', async ({ page, browser, baseURL }) => {
	await loginAs(page, 'owner@hotel.com');
	const today = await hotelToday(page);
	const staff = (await api<{ id: string; email: string }[]>(page, 'GET', '/api/staff')).body;
	const hoa = staff.find((s) => s.email === 'hoa@hotel.com')!.id;
	const monday = addDays(today, -((new Date(today + 'T00:00:00Z').getUTCDay() + 6) % 7));
	expect((await api(page, 'PUT', `/api/schedule/people/${hoa}`, { team: 'housekeeping', kind: 'full', maxWeekMinutes: 2880 })).status).toBe(200);
	made.push(((await api<{ shift: { id: string } }>(page, 'POST', '/api/schedule/shifts', { userId: hoa, day: today, start: 420, end: 900, team: 'housekeeping' })).body).shift.id);
	expect((await api(page, 'POST', `/api/schedule/publish?start=${monday}`)).status).toBe(200);
	const hoaPage = await personPage(browser, baseURL, 'hoa@hotel.com');
	await hoaPage.page.goto('/shift');
	await hoaPage.page.getByText('Next 7 days').first().click();
	await expect(hoaPage.page.getByText('07:00 - 15:00')).toBeVisible();
	await expect(hoaPage.page.getByText('No week is published yet, so the days are not listed.')).toHaveCount(0);
	await hoaPage.ctx.close();
});

test('the seven day tabs stay 44 px wide on a 320 px phone', async ({ page }) => {
	await page.setViewportSize({ width: 320, height: 700 });
	await loginAs(page, 'owner@hotel.com');
	const today = await hotelToday(page);
	const staff = (await api<{ id: string; email: string }[]>(page, 'GET', '/api/staff')).body;
	const hoa = staff.find((s) => s.email === 'hoa@hotel.com')!.id;
	await api(page, 'PUT', `/api/schedule/people/${hoa}`, { team: 'housekeeping', kind: 'full', maxWeekMinutes: 2880 });
	made.push(((await api<{ shift: { id: string } }>(page, 'POST', '/api/schedule/shifts', { userId: hoa, day: nextMonday(today), start: 420, end: 900, team: 'housekeeping' })).body).shift.id);
	await page.goto('/team/schedule');
	const first = page.locator('.strip button').first();
	await expect(first).toBeVisible();
	for (const b of await page.locator('.strip button').all()) expect((await b.boundingBox())!.width).toBeGreaterThanOrEqual(44);
});

test('on a desktop the Assign button and its More menu sit on one line', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 800 });
	await loginAs(page, 'mai@hotel.com');
	await page.goto('/team');
	const row = page.getByRole('table', { name: /^Needs a manager/ }).getByRole('row').nth(1);
	test.skip((await row.count()) === 0, 'the demo has nothing waiting for a manager');
	const assign = (await row.getByRole('button', { name: /^Assign to / }).boundingBox())!;
	const more = (await row.getByRole('button', { name: /^More for / }).boundingBox())!;
	expect(Math.abs(assign.y + assign.height / 2 - (more.y + more.height / 2))).toBeLessThan(8);
});

test('a front desk person on Team sees no tab bar with a single tab in it', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 800 });
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/team');
	await expect(page.getByRole('heading', { name: 'Team', level: 1 })).toBeVisible();
	await expect(page.getByRole('navigation', { name: 'Team', exact: true })).toHaveCount(0);
});

test('on a phone every staff bar label starts at the same edge and the toolbar sits on one row', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 900 });
	await loginAs(page, 'owner@hotel.com');
	const today = await hotelToday(page);
	const staff = (await api<{ id: string; email: string }[]>(page, 'GET', '/api/staff')).body;
	const hoa = staff.find((s) => s.email === 'hoa@hotel.com')!.id;
	await api(page, 'PUT', `/api/schedule/people/${hoa}`, { team: 'housekeeping', kind: 'full', maxWeekMinutes: 2880 });
	made.push(((await api<{ shift: { id: string } }>(page, 'POST', '/api/schedule/shifts', { userId: hoa, day: nextMonday(today), start: 420, end: 900, team: 'housekeeping' })).body).shift.id);
	await page.goto('/team/schedule');
	await expect(page.locator('.weekbar')).toBeVisible();
	const add = await page.getByRole('button', { name: 'Add shift' }).first().boundingBox();
	const publish = page.getByRole('button', { name: /^Publish/ }).first();
	if (await publish.count()) expect(Math.abs((await publish.boundingBox())!.y - add!.y)).toBeLessThan(4);
	const lefts = await page.locator('.phone .shift .time').evaluateAll((els) => els.map((e) => Math.round(e.getBoundingClientRect().left)));
	expect(new Set(lefts).size).toBeLessThanOrEqual(1);
});
