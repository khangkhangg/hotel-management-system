import { expect, test, type Locator, type Page } from '@playwright/test';

// The phone layout of Team, Issues and Inbox at 390 px; the lists are fixed so other specs cannot change them.
const box = async (l: Locator) => (await l.boundingBox())!;
const phone = async (page: Page, email: string, path: string) => {
	await page.setViewportSize({ width: 390, height: 844 });
	expect((await page.request.get('/api/test/login?email=' + encodeURIComponent(email))).status()).toBe(204);
	await page.goto(path);
};

test('team on a phone: title, one meta line, then the action row', async ({ page }) => {
	const lan = { id: 'l', name: 'Lan Vo', reasons: ['on_desk', 'speaks:en'] };
	const item = (n: number) => ({ kind: 'chat', id: 'c' + n, subject: 'Guest ' + n, role: 'front_desk', waitingMinutes: 3001, pastTarget: true, owner: null, suggested: lan, money: null });
	await page.route('**/api/team/now', (r) =>
		r.fulfill({ json: { asOf: '', waiting: 3, pastTarget: 3, onShift: 1, scheduled: 1, groups: [{ role: 'front_desk', nobodyOnDuty: false, items: [item(1), item(2), item(3)] }], rooms: [], housekeepers: ['Bao Tran'], today: [], off: [], office: [], roles: {} } })
	);
	await phone(page, 'mai@hotel.com', '/team');
	const row = page.getByRole('row', { name: /Guest 1/ });
	const title = await box(row.getByRole('cell').first());
	const age = await box(row.getByText('50 h 1 min'));
	const badge = await box(row.getByText('Past target'));
	const person = await box(row.getByText('Lan Vo'));
	const assign = await box(row.getByRole('button', { name: 'Assign to Lan' }));
	const mid = (b: { y: number; height: number }) => b.y + b.height / 2;
	expect(age.y).toBeGreaterThanOrEqual(title.y + title.height - 1);
	expect(Math.abs(mid(badge) - mid(age))).toBeLessThan(6);
	expect(Math.abs(mid(person) - mid(age))).toBeLessThan(6);
	expect(assign.y).toBeGreaterThanOrEqual(age.y + age.height);
	expect(assign.width).toBeGreaterThan((await box(row)).width * 0.7);
	const heading = await box(page.getByRole('heading', { name: 'Needs front desk (3)' }));
	expect(heading.height).toBeLessThan(36);
	expect((await box(page.getByRole('button', { name: 'Assign all 3 to Lan' }))).y).toBeGreaterThanOrEqual(heading.y + heading.height);
	expect((await box(page.getByRole('region', { name: 'Rooms at risk (0)' }).or(page.locator('section', { hasText: 'Rooms at risk (0)' })))).height).toBeLessThan(110);
	await page.screenshot({ path: 'test-results/team-phone.png', fullPage: true });
});

test('issues on a phone: a heading over the list, even gaps and equal buttons', async ({ page }) => {
	const ticket = (id: string, roomNumber: string, more: object) => ({ id, roomId: id, roomNumber, floor: 1, description: 'Water leaking.', status: 'open', blocksFrom: null, blocksTo: null, resolution: '', hasPhoto: false, askedBy: 'Linh', stoppedBy: '', escalated: false, waitingMin: 40, createdAt: '2026-11-23T00:00:00Z', ...more });
	await page.route('**/api/maintenance-tickets', (r) =>
		r.fulfill({ json: [ticket('a', '202', { escalated: true, blocksFrom: '2026-11-23', blocksTo: '2026-11-25' }), ticket('b', '104', { status: 'in_progress' })] })
	);
	await phone(page, 'owner@hotel.com', '/issues');
	const waiting = await box(page.getByRole('region', { name: 'Waiting for you' }));
	const heading = await box(page.getByRole('heading', { name: 'All problems' }));
	const report = await box(page.getByRole('button', { name: 'Report a problem' }));
	expect(Math.abs(heading.y - (waiting.y + waiting.height) - (waiting.y - (report.y + report.height)))).toBeLessThan(2);
	for (const [room, above] of [['202', /Blocked|Out of/], ['104', 'Water leaking.']] as const) {
		const row = page.getByRole('row', { name: new RegExp(room) });
		const [a, b] = await Promise.all((await row.getByRole('button', { name: /Start work|Stop selling|Mark fixed/ }).all()).map(box));
		expect(Math.abs(a.width - b.width)).toBeLessThan(2);
		const text = await box(row.getByText(above).last());
		expect(a.y - (text.y + text.height)).toBeGreaterThanOrEqual(12);
	}
	await page.screenshot({ path: 'test-results/issues-phone.png', fullPage: true });
});

test('inbox on a phone: the kind chips stay on one row', async ({ page }) => {
	await phone(page, 'mai@hotel.com', '/inbox');
	const chips = page.getByRole('group').filter({ has: page.getByRole('button', { name: /^All kinds/ }) });
	await expect(chips.getByRole('button', { name: /^Alerts/ })).toBeVisible();
	const ys = await Promise.all((await chips.getByRole('button').all()).map(async (b) => (await box(b)).y));
	expect(ys).toHaveLength(5);
	expect(new Set(ys).size).toBe(1);
	expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
	await chips.getByRole('button', { name: /^Alerts/ }).click();
	await expect(chips.getByRole('button', { name: /^Alerts/ })).toBeInViewport();
	await page.screenshot({ path: 'test-results/inbox-phone.png' });
});
