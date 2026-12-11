import { expect, test, type Browser, type Page } from '@playwright/test';
import { api, personPage } from './auto-helpers.ts';

test.skip(process.env.HOTEL_DEMO !== '1', 'needs the demo hotel (HOTEL_DEMO=1), which has cleaning tasks');

const signIn = (browser: Browser, baseURL: string | undefined, email: string, width = 1280) =>
	personPage(browser, baseURL, email, { width, height: 900 });
const send = (page: Page, method: string, path: string, data: unknown) => api<{ id: string }>(page, method, path, data);

type Task = { id: string; roomNumber: string; status: string };

const planJson = (extra: object) => ({ asOf: '12:00', applied: false, lanes: [], noCleaner: [], off: [], atLimit: [], ...extra });

test('rooms manager: the plan says who is off, who is at the limit, and a guest still in the room', async ({ browser, baseURL }) => {
	const mai = await signIn(browser, baseURL, 'mai@hotel.com');
	await mai.page.route('**/api/team/plan', async (route) => {
		if (route.request().method() !== 'GET') return route.continue();
		const res = await route.fetch(); // keeps the real headers, so the cross-origin call is allowed
		await route.fulfill({
			response: res,
			json: planJson({
				lanes: [{ id: 'a', name: 'Hoa Dang', minutes: 30, finishes: '12:30', rooms: [{ roomId: 'r', number: '205', arrival: '12:00', readyBy: '12:30', lateMinutes: 30, guestIn: true }] }],
				off: [{ id: 'u1', name: 'Tuan Le', from: '12:30' }],
				atLimit: [{ name: 'Daniel Tran', hours: 48, limit: 48 }]
			})
		});
	});
	await mai.page.goto('/rooms');
	await expect(mai.page.getByText('Room 205: guest arrives 12:00, ready 12:30 (30 min late)')).toBeVisible();
	await expect(mai.page.getByText('Guest still in room 205').first()).toBeVisible();
	await expect(mai.page.getByText('Tuan Le is off sick from 12:30')).toBeVisible();
	await expect(mai.page.getByText('Daniel Tran works 48 of 48 hours this week, so gets rooms last')).toBeVisible();
	await mai.ctx.close();
});

test('rooms manager: marking a cleaner off sick shows on the plan and can be undone', async ({ browser, baseURL }) => {
	const mai = await signIn(browser, baseURL, 'mai@hotel.com');
	await mai.page.goto('/rooms');
	await mai.page.getByText('By person', { exact: true }).click();
	await mai.page.getByRole('button', { name: 'Mark Tuan Le off sick' }).click();
	await mai.page.getByLabel('Off from').fill('12:30');
	await mai.page.getByRole('button', { name: 'Mark off sick' }).click();
	await expect(mai.page.getByText('Tuan Le is off sick from 12:30')).toBeVisible();
	await mai.page.getByRole('button', { name: 'Back at work' }).click();
	await expect(mai.page.getByText('Tuan Le is off sick')).toHaveCount(0);
	await mai.ctx.close();
});

test('rooms phone: the cleaner card says what the arriving guest asked for', async ({ browser, baseURL }) => {
	const mai = await signIn(browser, baseURL, 'mai@hotel.com');
	// a service worker answers the task list from its own copy, which skips the route below
	const hoa = await personPage(browser, baseURL, 'hoa@hotel.com', { width: 390, height: 900 }, 'block');
	const today = (await api<{ today: string }[]>(mai.page, 'GET', '/api/properties')).body[0].today;
	const hoaId = (await api<{ id: string }[]>(mai.page, 'GET', '/api/colleagues?q=Hoa')).body![0].id;
	const todo = (await api<Task[]>(mai.page, 'GET', `/api/housekeeping/tasks?date=${today}`)).body!.find((x) => x.status === 'todo')!;
	await send(mai.page, 'PATCH', `/api/housekeeping/tasks/${todo.id}`, { status: 'todo', assignedTo: hoaId });
	await hoa.page.route('**/api/housekeeping/tasks?*', async (route) => {
		const res = await route.fetch();
		const rows = (await res.json()) as { id: string }[];
		await route.fulfill({ response: res, json: rows.map((x) => (x.id === todo.id ? { ...x, requests: 'baby cot' } : x)) });
	});
	await hoa.page.goto('/rooms');
	await expect(hoa.page.getByText('Add: baby cot')).toBeVisible();
	await mai.ctx.close();
	await hoa.ctx.close();
});

// A room that was sent back and is waiting again, so the inspector can take a second look.
async function sentBackRoom(page: Page) {
	const rooms = (await api<{ id: string; number: string; status: string }[]>(page, 'GET', '/api/rooms')).body!;
	const room = rooms.filter((r) => r.status === 'clean')[1];
	await send(page, 'PATCH', `/api/rooms/${room.id}/status`, { status: 'inspect' });
	expect((await send(page, 'POST', `/api/rooms/${room.id}/inspection`, { failed: ['bathroom'], note: 'Hair in the drain' })).status).toBe(204);
	await send(page, 'PATCH', `/api/rooms/${room.id}/status`, { status: 'inspect' });
	return room;
}

test('inspection: a second inspector sees why the room was sent back', async ({ browser, baseURL }) => {
	const mai = await signIn(browser, baseURL, 'mai@hotel.com');
	const room = await sentBackRoom(mai.page);
	await mai.page.goto('/rooms');
	await mai.page.getByRole('row').filter({ hasText: new RegExp(`\\b${room.number}\\b`) }).getByRole('button', { name: /Inspect room/ }).click();
	await expect(mai.page.getByText('Second look')).toBeVisible();
	await expect(mai.page.getByText(/Sent back by Mai Pham at \d{1,2}:\d\d( [AP]M)?: Bathroom/)).toBeVisible();
	await mai.ctx.close();
});

test('inspection: the front desk reads the inspections of a room and cannot change them', async ({ browser, baseURL }) => {
	const mai = await signIn(browser, baseURL, 'mai@hotel.com');
	const lan = await signIn(browser, baseURL, 'lan@hotel.com');
	const room = await sentBackRoom(mai.page);
	await lan.page.goto('/rooms');
	await expect(lan.page.getByRole('button', { name: /^(Start|Mark clean|Inspect room)/ })).toHaveCount(0);
	// The button names its room. A room with two cleaning tasks has two rows, and either opens the room.
	await lan.page.getByRole('button', { name: new RegExp(`^Details ${room.number}$`) }).first().click();
	await expect(lan.page.getByRole('heading', { name: 'Inspections today' })).toBeVisible();
	await expect(lan.page.getByText(/Mai Pham, \d{1,2}:\d\d( [AP]M)?: sent back, Bathroom/)).toBeVisible();
	await mai.ctx.close();
	await lan.ctx.close();
});
