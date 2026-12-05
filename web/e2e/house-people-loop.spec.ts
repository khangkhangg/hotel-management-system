import { expect, test } from '@playwright/test';
import { addDays, api, hotelToday, loginAs, personPage } from './auto-helpers.ts';

const nextMonday = (today: string) => addDays(today, 7 - ((new Date(today + 'T00:00:00Z').getUTCDay() + 6) % 7));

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
	expect((await api(page, 'POST', '/api/schedule/shifts', { userId: hoa, day: today, start: 420, end: 900, team: 'housekeeping' })).status).toBe(201);
	expect((await api(page, 'POST', `/api/schedule/publish?start=${monday}`)).status).toBe(200);
	const hoaPage = await personPage(browser, baseURL, 'hoa@hotel.com');
	await hoaPage.page.goto('/shift');
	await hoaPage.page.getByText('Next 7 days').first().click();
	await expect(hoaPage.page.getByText('07:00 - 15:00')).toBeVisible();
	await expect(hoaPage.page.getByText('Your manager has not published a week yet.')).toHaveCount(0);
	await hoaPage.ctx.close();
});
