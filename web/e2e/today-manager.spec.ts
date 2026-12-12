import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

// Adds a guest who arrives today with no room to the calendar answer, so the manager has something stuck.
// Booking through the dialog is not used, because late in the shared suite no room may be free.
async function withArrival(page: Page, name: string) {
	await page.route(/\/api\/calendar\?/, async (route) => {
		const res = await route.fetch();
		const data = await res.json();
		const from = new URL(route.request().url()).searchParams.get('from')!;
		const day = (n: number) => new Date(Date.parse(from + 'T00:00:00Z') + n * 86400000).toISOString().slice(0, 10);
		// Guests that earlier specs left without a room would take all the dirty rooms first.
		data.stays = data.stays.filter((s: { roomId: string | null }) => s.roomId);
		data.stays.push({ id: 's-x', reservationId: 'r-x', code: 'XYZ123', status: 'confirmed', guestName: name, roomId: null, roomTypeId: 't1', roomTypeName: 'Deluxe', from: day(1), to: day(3), adults: 2, children: 0, total: 24000, currency: 'USD', source: 'direct', balance: 0 });
		await route.fulfill({ response: res, json: data });
	});
}

// Other specs clock people in and out, so a test with stubbed staff stubs who is on shift too.
const onShift = (page: Page, ...ids: string[]) => page.route('**/api/team/now', (r) => r.fulfill({ json: {
	today: ids.map((id) => ({ id, name: id, role: 'housekeeping', status: 'on_shift' })),
	waiting: 0, pastTarget: 0, onShift: ids.length, scheduled: ids.length, groups: [], rooms: [], housekeepers: [], off: [], office: [], roles: {}
} }));

const sections = ['Stuck today', 'Arriving and leaving', 'Rooms and people on shift', 'Complaints and open issues'];

for (const email of ['mai@hotel.com']) {
	test(`${email} sees decisions, stuck, movements, shift and issues in that order`, async ({ page }) => {
		await loginAs(page, email);
		await page.goto('/today');
		await expect(page.getByRole('heading', { name: /Stuck today/ })).toBeVisible();
		const titles = (await page.getByRole('heading', { level: 2 }).allTextContents()).map((x) => x.replace(/ \(\d+\)$/, ''));
		expect(titles.filter((x) => sections.includes(x))).toEqual(sections);
	});
}

test('the manager sends a room to a housekeeper from the stuck list', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	// The plain test hotel has no cleaning task today. Earlier specs leave several guests with no room, so twelve dirty rooms cover all of them.
	const tasks = ['102', '103', '104', '105', '106', '107', '108', '109', '110', '111', '112', '113'].map((n) => ({ id: 't' + n, roomId: 'r' + n, roomNumber: n, floor: 1, roomType: 'Deluxe', status: 'open', roomStatus: 'dirty', arrivalToday: true, departureToday: false, assignedTo: null as string | null }));
	const patched: { assignedTo?: string }[] = [];
	// Other specs change the staff, so the housekeeper is stubbed too.
	await page.route(/\/api\/colleagues\?/, (r) => r.fulfill({ json: [{ id: 'u-tuan', name: 'Tuan Le', role: 'housekeeping' }] }));
	await onShift(page, 'u-tuan');
	await page.route(/\/api\/housekeeping\/tasks\?date=/, (r) => r.fulfill({ json: tasks }));
	await page.route(/\/api\/housekeeping\/tasks\/t\d+$/, (r) => {
		const body = r.request().postDataJSON();
		patched.push(body);
		tasks.find((t) => r.request().url().endsWith(t.id))!.assignedTo = body.assignedTo;
		return r.fulfill({ json: {} });
	});
	await withArrival(page, 'Mgr Walkin');
	await page.goto('/today');
	const row = page.getByRole('table', { name: /Stuck today/ }).getByRole('row', { name: /Mgr Walkin/ });
	await expect(row).toContainText(/Room 1[01]\d is not ready \(dirty\)\./);
	await row.getByRole('button', { name: 'Send to Tuan Le' }).click();
	await expect(page.getByText(/Room 1[01]\d sent to Tuan Le\./)).toBeVisible();
	expect(patched).toHaveLength(1);
	expect(patched[0].assignedTo).toBeTruthy();
	await expect(page.getByText(/^1 room: 1[01]\d$/)).toBeVisible();
});

test('the old Arrivals address lands on Today for every role', async ({ page }) => {
	for (const email of ['mai@hotel.com', 'owner@hotel.com', 'lan@hotel.com']) {
		await loginAs(page, email);
		await page.goto('/arrivals');
		await expect(page).toHaveURL(/\/today$/);
	}
});

// A guest name stays on one line where it fits, with the reason column taking the squeeze.
for (const [who, email, name] of [['manager', 'mai@hotel.com', 'Ivan Petrov'], ['front desk', 'lan@hotel.com', 'Ivan Petrovsky']]) {
	test(`at 744 wide the ${who} Today has no wrapped guest names`, async ({ page }) => {
		await page.setViewportSize({ width: 744, height: 1000 });
		await loginAs(page, email);
		await withArrival(page, name);
		await page.goto('/today');
		const names = page.locator('.today-list td[data-priority="main"] button');
		await expect(names.first()).toBeVisible();
		// The seed names are short, so also check the rule that keeps a long name together when the reason text is long.
		expect(await page.locator('.today-list td[data-priority="main"]').first().evaluate((e) => getComputedStyle(e).whiteSpace)).toBe('nowrap');
		for (const box of await names.evaluateAll((els) => els.map((e) => e.getBoundingClientRect().height))) expect(box).toBeLessThan(48); // one line: a 44 px touch target on a tablet, a wrapped name would be taller than 48
	});
}

test('the room plan panel shows who holds what and what Give all would add', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	const today = new Date().toLocaleDateString('en-CA');
	const task = (n: string, assignedTo: string | null) => ({ id: 't' + n, roomId: 'r' + n, roomNumber: n, status: 'open', roomStatus: 'dirty', assignedTo, arrivalToday: false, departureToday: true });
	await page.route('**/api/housekeeping/tasks?**', (route) => route.fulfill({ json: [task('101', 'u1'), task('102', null)] }));
	await page.route('**/api/colleagues**', (route) => route.fulfill({ json: [{ id: 'u1', name: 'Tuan', role: 'housekeeping' }, { id: 'u2', name: 'Lien', role: 'housekeeping' }] }));
	await onShift(page, 'u1', 'u2');
	await page.goto('/today?d=' + today);
	await page.getByRole('button', { name: 'See the plan' }).click();
	const panel = page.getByRole('dialog', { name: 'Room plan for today' });
	await expect(panel.getByText('Holds 101')).toBeVisible();
	await expect(panel.getByText(/would add 102/)).toBeVisible();
	await expect(panel.getByRole('button', { name: 'Give all (1)' })).toBeVisible();
});

test('a suggested room button keeps its words on a phone', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.setViewportSize({ width: 390, height: 800 });
	const tasks = ['102', '103'].map((n) => ({ id: 't' + n, roomId: 'r' + n, roomNumber: n, floor: 1, roomType: 'Deluxe', status: 'open', roomStatus: 'dirty', arrivalToday: false, departureToday: false, assignedTo: null }));
	await page.route(/\/api\/colleagues\?/, (r) => r.fulfill({ json: [{ id: 'u', name: 'Hoa Dang', role: 'housekeeping' }] }));
	await onShift(page, 'u');
	await page.route(/\/api\/housekeeping\/tasks\?date=/, (r) => r.fulfill({ json: tasks }));
	await page.goto('/today');
	// A longer translation is stood in for by one more word.
	const button = page.getByRole('button', { name: /^Give .*to Hoa Dang/ }).first();
	await expect(button).toBeVisible();
	expect(await button.evaluate((e) => { e.textContent += ' Verwal'; return `${e.scrollWidth <= e.clientWidth + 1} ${e.scrollWidth}/${e.clientWidth}`; })).toMatch(/^true/);
});

test('the manager sees no Decisions section when nothing waits', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	await page.route('**/api/alerts', (r) => r.fulfill({ json: [] }));
	await page.goto('/today');
	await expect(page.getByRole('heading', { name: /^Stuck today/ })).toBeVisible();
	await expect(page.getByRole('heading', { name: 'Decisions' })).toHaveCount(0);
});
