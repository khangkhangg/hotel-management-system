import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { api, loginAs, personPage } from './auto-helpers';

// Duty: clock in and out on the phone (in Vietnamese for Hoa) and on the shared desk tablet.

const noSideways = async (page: Page) => {
	for (const width of [375, 744]) {
		await page.setViewportSize({ width, height: 900 });
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), `no sideways scroll at ${width}`).toBe(true);
	}
};

const axe = async (page: Page) => {
	const result = await new AxeBuilder({ page }).analyze();
	expect(result.violations.map((v) => `${v.id}: ${v.nodes[0]?.html}`)).toEqual([]);
};

test.use({ reducedMotion: 'reduce' }); // the screen fades in over 200 ms, and axe reads half-faded text as low contrast

test('a housekeeper clocks in and out on her phone in Vietnamese, and the leave sheet works', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const { ctx, page } = await personPage(browser, baseURL, 'hoa@hotel.com');
	await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi')); // the shift screen follows the chosen language
	try {
		await page.goto('/shift');
		await expect(page.getByRole('heading', { name: 'Ca làm của tôi', level: 1 })).toBeVisible();
		await page.getByRole('button', { name: 'Vào ca', exact: true }).click();
		await expect(page.getByText(/Đã vào ca lúc \d\d:\d\d/)).toBeVisible();
		await expect(page.getByRole('button', { name: 'Hoàn tác' })).toBeVisible();
		await noSideways(page);
		await axe(page);

		await page.getByRole('button', { name: 'Bắt đầu nghỉ' }).click();
		await expect(page.getByText('Đang nghỉ').first()).toBeVisible();
		await page.getByRole('button', { name: 'Hết giờ nghỉ' }).click();
		await page.getByRole('button', { name: 'Ra ca', exact: true }).click();
		await expect(page.getByRole('heading', { name: 'Ra ca bây giờ?' })).toBeVisible();
		await page.getByRole('button', { name: 'Tiếp tục làm' }).click();
		await expect(page.getByRole('button', { name: 'Ra ca', exact: true })).toBeVisible();
		await page.getByRole('button', { name: 'Ra ca', exact: true }).click();
		await page.getByRole('dialog').getByRole('button', { name: 'Ra ca', exact: true }).click();
		await expect(page.getByRole('button', { name: 'Vào ca', exact: true })).toBeVisible();

		await page.getByRole('button', { name: '7 ngày tới' }).click();
		await expect(page.getByText('Chưa công bố tuần nào nên chưa có danh sách ngày. Ca hôm nay ở trên vẫn tính.')).toBeVisible();
		await page.getByRole('button', { name: 'Xin nghỉ' }).click();
		await page.getByLabel('Lý do').fill('Việc gia đình');
		await page.getByRole('button', { name: 'Gửi yêu cầu' }).click();
		await expect(page.getByText('Đang chờ duyệt')).toBeVisible();
		await axe(page);
	} finally {
		await ctx.close();
	}
});

test('a front desk person clocks in in English, undoes it, takes a break and clocks out after a question', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const { ctx, page } = await personPage(browser, baseURL, 'daniel@hotel.com', {
		width: 390,
		height: 900
	});
	try {
		await page.goto('/shift');
		await page.getByRole('button', { name: 'Clock in', exact: true }).click();
		await expect(page.getByText(/Clocked in \d\d:\d\d/)).toBeVisible();
		await page.getByRole('button', { name: 'Undo' }).click();
		await expect(page.getByText('No shift started')).toBeVisible();
		await page.getByRole('button', { name: 'Clock in', exact: true }).click();
		await page.getByLabel('Add a note (optional)').fill('Room 205 needs a look');
		await page.getByRole('button', { name: 'Start break' }).click();
		await page.getByRole('button', { name: 'End break' }).click();
		await page.getByRole('button', { name: 'Clock out', exact: true }).click();
		await expect(page.getByRole('heading', { name: 'Clock out now?' })).toBeVisible();
		await page.getByRole('dialog').getByRole('button', { name: 'Clock out', exact: true }).click();
		await expect(page.getByRole('button', { name: 'Clock in', exact: true })).toBeVisible();

		const mgr = await personPage(browser, baseURL, 'mai@hotel.com');
		// the manager sees the finished shift with the note, and Tuan on duty now
		const shifts = await api<{ name: string; endKind: string; handoverNote: string }[]>(mgr.page, 'GET', '/api/duty/shifts');
		expect(shifts.body.find((s) => s.name === 'Daniel Tran')).toMatchObject({
			endKind: 'manual',
			handoverNote: 'Room 205 needs a look'
		});
		const now = await api<{ name: string; role: string }[]>(mgr.page, 'GET', '/api/duty/now');
		await mgr.ctx.close();
		expect(now.body.map((p) => p.name)).toContain('Tuan Le');
	} finally {
		await ctx.close();
	}
});

test('a clock-in with no signal is kept on the phone and sent when the connection is back', async ({ browser, baseURL }) => {
	const { ctx, page } = await personPage(browser, baseURL, 'minh@hotel.com', {
		width: 390,
		height: 900
	});
	await page.addInitScript(() => localStorage.setItem('staffLocale', 'vi')); // the shift screen follows the chosen language
	try {
		await page.goto('/shift');
		await expect(page.getByRole('button', { name: 'Vào ca', exact: true })).toBeVisible();
		await ctx.setOffline(true);
		await page.getByRole('button', { name: 'Vào ca', exact: true }).click();
		await expect(page.getByText('Đã lưu trên điện thoại. Sẽ gửi khi có mạng.')).toBeVisible();
		await expect(page.getByRole('button', { name: 'Ra ca', exact: true })).toBeVisible();
		await ctx.setOffline(false);
		await expect(page.getByText('Đã lưu trên điện thoại. Sẽ gửi khi có mạng.')).toBeHidden({ timeout: 20_000 });
		const now = await api<{ name: string }[]>(page, 'GET', '/api/duty/me');
		expect(now.status).toBe(200);
		await page.getByRole('button', { name: 'Ra ca', exact: true }).click();
		await page.getByRole('dialog').getByRole('button', { name: 'Ra ca', exact: true }).click();
	} finally {
		await ctx.close();
	}
});

test('the desk kiosk: wrong PIN, right PIN, confirmation that clears itself', async ({ page }) => {
	test.setTimeout(120_000);
	await loginAs(page, 'lan@hotel.com');
	await page.setViewportSize({ width: 744, height: 1000 });
	await page.goto('/kiosk');
	await expect(page.getByRole('heading', { name: 'Pick your name' })).toBeVisible();
	await noSideways(page);
	await axe(page);
	await page.setViewportSize({ width: 744, height: 1000 });

	await page.getByRole('button', { name: /Daniel Tran/ }).click();
	await expect(page.getByRole('heading', { name: 'Daniel Tran, enter your PIN' })).toBeVisible();
	for (const d of '0000') await page.getByRole('button', { name: `Digit ${d}` }).click();
	await page.getByRole('button', { name: 'Clock in' }).click();
	await expect(page.getByRole('alert')).toHaveText('That PIN is not right.');
	for (const d of '4821') await page.keyboard.press(d);
	await page.getByRole('button', { name: 'Clock in' }).click();
	await expect(page.getByRole('heading', { name: 'Daniel Tran, you are clocked in.' })).toBeVisible();
	await expect(page.getByText(/Back to the list in \d s/)).toBeVisible();
	await expect(page.getByRole('heading', { name: 'Pick your name' })).toBeVisible({ timeout: 9000 });

	// clocking out always asks first
	await page.getByRole('button', { name: /Daniel Tran/ }).click();
	for (const d of '4821') await page.keyboard.press(d);
	await page.getByRole('button', { name: 'Clock out' }).click();
	await expect(page.getByRole('heading', { name: 'Clock out Daniel Tran?' })).toBeVisible();
	await page.getByRole('button', { name: 'Stay clocked in' }).click();
	await page.getByRole('dialog').waitFor({ state: 'detached' });
	await page.getByRole('button', { name: 'Clock out' }).click();
	await page.getByRole('dialog').getByRole('button', { name: 'Clock out' }).click();
	await expect(page.getByRole('heading', { name: 'Daniel Tran, you are clocked out.' })).toBeVisible();
});

test('the kiosk and the shift screen hold in right-to-left and at 390 wide', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	for (const path of ['/shift', '/kiosk']) { // the kiosk holds the session, so it comes last
		await page.goto(path);
		await page.evaluate(() => (document.documentElement.dir = 'rtl'));
		await page.setViewportSize({ width: 390, height: 900 });
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), `${path} rtl`).toBe(true);
		await page.evaluate(() => (document.documentElement.dir = 'ltr'));
	}
});

test('a person without the permission cannot read the team hours', async ({ page }) => {
	await loginAs(page, 'tuan@hotel.com');
	expect((await api(page, 'GET', '/api/duty/shifts')).status).toBe(403);
	expect((await api(page, 'GET', '/api/duty/now')).status).toBe(403);
});
