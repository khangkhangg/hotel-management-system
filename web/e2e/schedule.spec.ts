import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { addDays, api, hotelToday, loginAs, personPage } from './auto-helpers.ts';

// A page that is still fading in fails the contrast check, so the pages here do not animate.
test.use({ reducedMotion: 'reduce' });

const nextMonday = (today: string) => {
	const d = new Date(today + 'T00:00:00Z').getUTCDay();
	return addDays(today, 7 - ((d + 6) % 7));
};

test('a manager sees Thursday wait on leave, approves it with a cover, and publishes the week', async ({ page, browser, baseURL }) => {
	await loginAs(page, 'owner@hotel.com');
	const monday = nextMonday(await hotelToday(page));
	const thu = addDays(monday, 3);
	const staff = (await api<{ id: string; email: string }[]>(page, 'GET', '/api/staff')).body;
	const id = (email: string) => staff.find((s) => s.email === email)!.id;
	for (const [email, team] of [['tuan@hotel.com', 'housekeeping'], ['hoa@hotel.com', 'housekeeping'], ['daniel@hotel.com', 'housekeeping']]) {
		expect((await api(page, 'PUT', `/api/schedule/people/${id(email)}`, { team, kind: 'full', maxWeekMinutes: 2880 })).status).toBe(200);
	}
	expect((await api(page, 'PUT', '/api/schedule/need', { day: thu, team: 'housekeeping', blocks: [{ start: 420, end: 900, people: 2 }] })).status).toBe(200);
	for (const email of ['tuan@hotel.com', 'hoa@hotel.com']) {
		const r = await api(page, 'POST', '/api/schedule/shifts', { userId: id(email), day: thu, start: 420, end: 900, team: 'housekeeping' });
		expect(r.status).toBe(201);
	}
	const tuan = await personPage(browser, baseURL, 'tuan@hotel.com');
	expect((await api(tuan.page, 'POST', '/api/schedule/leave', { firstDay: thu, lastDay: thu, note: 'Family wedding' })).status).toBe(201);
	await tuan.ctx.close();

	await page.goto('/team/schedule');
	await expect(page.getByRole('heading', { name: 'Schedule', level: 1 })).toBeVisible();
	await expect(page.getByText('Staff do not see it until you publish.')).toBeVisible();
	await expect(page.getByText('8 h of 16 h if leave approved')).toBeVisible();

	// The gap cell explains itself and offers the fix next to it.
	await page.locator(`[data-cell="${thu}-housekeeping"]`).click();
	const pop = page.getByRole('dialog').filter({ hasText: 'asked for leave' });
	await expect(pop).toContainText('Tuan Le asked for leave. If approved, 8 h of 16 h.');
	await expect(pop).toContainText('Daniel Tran 07:00 to 15:00');
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	await page.keyboard.press('Escape');
	await expect(pop).toBeHidden();

	// The leave panel shows the effect first, then approves with the cover.
	await page.getByRole('button', { name: /Leave asked/ }).first().click();
	const panel = page.getByRole('dialog', { name: /Tuan Le, leave/ });
	await expect(panel.getByRole('heading', { name: 'Effect' })).toBeVisible();
	await expect(panel).toContainText('Daniel Tran works 07:00 to 15:00');
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	await panel.getByRole('button', { name: 'Approve with Daniel Tran as cover' }).click();
	await expect(page.getByText("Tuan Le's leave is approved.")).toBeVisible();
	await expect(page.getByText('8 h of 16 h if leave approved')).toBeHidden();

	// Publishing names who gets the week and what is still short.
	await page.getByRole('button', { name: 'Publish week' }).click();
	const dialog = page.getByRole('dialog', { name: 'Publish the week?' });
	await expect(dialog).toContainText('to 2 people');
	await dialog.getByRole('button', { name: /Publish/ }).click();
	await expect(page.getByText('Published', { exact: true })).toBeVisible();

	// Staff read their own published shifts only.
	const hoa = await personPage(browser, baseURL, 'hoa@hotel.com');
	const mine = await api<{ shifts: { day: string }[] }>(hoa.page, 'GET', `/api/schedule/mine?start=${monday}`);
	expect(mine.body.shifts.map((s) => s.day)).toEqual([thu]);
	const desk = await api(hoa.page, 'GET', `/api/schedule/week?start=${monday}`);
	expect(desk.status).toBe(403);
	await hoa.ctx.close();

	await page.goto('/team/time-off');
	await expect(page.getByRole('heading', { name: 'Time off', level: 1 })).toBeVisible();
	await expect(page.getByRole('table', { name: 'Leave requests' })).toContainText('Tuan Le');
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});

for (const width of [375, 744]) {
	test(`the schedule does not scroll sideways at ${width}px`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await loginAs(page, 'owner@hotel.com');
		await page.goto('/team/schedule');
		await expect(page.getByRole('heading', { name: 'Schedule', level: 1 })).toBeVisible();
		await expect(page.getByText(/planned/).first()).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
	});
}
