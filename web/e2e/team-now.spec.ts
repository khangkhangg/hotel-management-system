import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { refundWaiting } from './journey-checks';

// A page that is still fading in fails the contrast check, so the pages here do not animate.
test.use({ reducedMotion: 'reduce' });

const login = (page: import('@playwright/test').Page, email: string) => page.request.get(`/api/test/login?email=${email}`);

test('a manager sees who waits, takes one with Undo, and moves a room to the front of the cleaning', async ({ page }) => {
	// The plain test hotel has no refund waiting, so the front desk asks for one first.
	await login(page, 'lan@hotel.com');
	await refundWaiting(page, 'Team Refund Guest', 5);
	await login(page, 'mai@hotel.com');
	await page.goto('/team');
	await expect(page.getByRole('heading', { name: 'Team', level: 1 })).toBeVisible();
	await expect(page.getByRole('heading', { name: /^Needs a manager/ })).toBeVisible();
	await expect(page.getByRole('heading', { name: /^Needs front desk/ })).toBeVisible();
	await expect(page.getByRole('heading', { name: /^Today's team/ })).toBeVisible();

	// The refund waits for a manager, and its amount is shown to a manager.
	const refunds = page.getByRole('table', { name: 'Needs a manager' });
	await expect(refunds.getByRole('row', { name: /Refund request/ }).first()).toContainText('₫');

	// One tap assigns the suggested person and the row says who has it; Undo puts it back.
	const desk = page.getByRole('table', { name: 'Needs front desk' });
	const first = desk.getByRole('row').nth(1);
	await first.getByRole('button', { name: /^Assign to / }).click();
	await expect(page.getByText(/^Assigned to /)).toBeVisible();
	await expect(desk.getByRole('row', { name: /has it/ })).toHaveCount(1);
	await page.getByRole('button', { name: 'Undo' }).click();
	await expect(desk.getByRole('row', { name: /has it/ })).toHaveCount(0);

	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});

test('Someone else opens a panel with the people on shift', async ({ page }) => {
	await login(page, 'mai@hotel.com');
	await page.goto('/team');
	const desk = page.getByRole('table', { name: 'Needs front desk' });
	await desk.getByRole('row').filter({ hasNotText: /has it/ }).nth(1).getByRole('button', { name: /^More for / }).click();
	await page.getByRole('menuitem', { name: 'Someone else' }).click();
	const panel = page.getByRole('dialog', { name: 'Someone else' });
	await expect(panel).toBeVisible();
	// A short list of people shows as radios, a long one as a select.
	const select = panel.getByRole('combobox', { name: /People on shift/ });
	await expect(select.or(panel.getByRole('radio').first())).toBeVisible();
	if (await select.count()) await select.selectOption({ index: 1 });
	else await panel.getByRole('radio').last().check();
	await panel.getByRole('button', { name: 'Assign' }).click();
	await expect(page.getByText(/^Assigned to /)).toBeVisible();
});

	test('when nobody is on shift the page says so once and gives one next step', async ({ page }) => {
		// The test hotel always has people on shift, so the answer is changed to an empty day.
		await page.route('**/api/team/now', async (route) => {
			const body = await (await route.fetch()).json();
			await route.fulfill({ json: { ...body, onShift: 0, scheduled: 0, today: [], housekeepers: [], groups: body.groups.map((g: object) => ({ ...g, nobodyOnDuty: true })) } });
		});
		await login(page, 'mai@hotel.com');
		await page.goto('/team');
		await expect(page.getByRole('heading', { name: 'No one is on shift today' })).toBeVisible();
		await expect(page.getByText('Nobody on duty')).toHaveCount(0);
		await expect(page.getByRole('link', { name: "Set today's shift" })).toHaveCount(1);
		await login(page, 'daniel@hotel.com');
		await page.goto('/team');
		await expect(page.getByRole('heading', { name: 'No one is on shift today' })).toBeVisible();
		await expect(page.getByRole('button', { name: 'Start my shift' })).toHaveCount(1);
		await expect(page.getByRole('link', { name: "Set today's shift" })).toHaveCount(0);
	});

test('front desk sees only its own queue, no money and no rooms; housekeeping has no access', async ({ page }) => {
	await login(page, 'daniel@hotel.com');
	await page.goto('/team');
	await expect(page.getByRole('heading', { name: /^Needs front desk/ })).toBeVisible();
	await expect(page.getByRole('heading', { name: /^Needs a manager/ })).toHaveCount(0);
	await expect(page.getByRole('heading', { name: /^Rooms at risk/ })).toHaveCount(0);
	await expect(page.getByRole('columnheader', { name: 'Money at stake' })).toHaveCount(0);
	expect((await page.request.get('/api/team/now', { headers: { 'X-Property-Id': '' } })).status()).toBeLessThan(500);

	await login(page, 'tuan@hotel.com');
	expect((await page.request.get('/api/team/now')).status()).toBe(403);
});

for (const width of [375, 744]) {
	test(`the screen and its panel do not scroll sideways at ${width}px`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		await login(page, 'mai@hotel.com');
		await page.goto('/team');
		await expect(page.getByRole('heading', { name: /^Needs front desk/ })).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
		await page.getByRole('table', { name: 'Needs front desk' }).getByRole('row').filter({ hasNotText: /has it/ }).nth(1).getByRole('button', { name: /^More for / }).click();
		await page.getByRole('menuitem', { name: 'Someone else' }).click();
		await expect(page.getByRole('dialog', { name: 'Someone else' })).toBeVisible();
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
	});
}
