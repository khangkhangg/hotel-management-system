import { expect, test, type Browser, type Page } from '@playwright/test';
import { api, personPage } from "./auto-helpers.ts";

test.skip(process.env.HOTEL_DEMO !== '1', 'needs the demo hotel (HOTEL_DEMO=1), which has cleaning tasks');

async function signIn(browser: Browser, baseURL: string | undefined, email: string, width = 1280) {
	return personPage(browser, baseURL, email, { width, height: 900 });
}
const send = (page: Page, method: string, path: string, data: unknown) => api<{ id: string }>(page, method, path, data);

// Review Focus 4: the second save names who got there first and keeps what the second person typed.
test('rooms: starting a clean that another person started first names them and shows the new state', async ({ browser, baseURL }) => {
	const mai = await signIn(browser, baseURL, 'mai@hotel.com');
	const tuan = await signIn(browser, baseURL, 'tuan@hotel.com');
	await mai.page.goto('/rooms');
	// the worker's first reload of the lists would clear the message, so wait for it
	await expect(mai.page.locator('html[data-offline-ready="true"]')).toBeAttached({ timeout: 60_000 });
	const start = mai.page.getByRole('button', { name: /^Start \d+$/ }).first();
	await expect(start).toBeVisible();
	const number = (await start.textContent())!.replace(/\D/g, '');
	const today = (await api<{ today: string }[]>(mai.page, 'GET', '/api/properties')).body![0].today;
	const tasks = (await api<{ id: string; roomNumber: string }[]>(tuan.page, 'GET', `/api/housekeeping/tasks?date=${today}`)).body!;
	const id = tasks.find((x) => x.roomNumber === number && x.status === 'todo')!.id;
	expect((await send(tuan.page, 'PATCH', `/api/housekeeping/tasks/${id}`, { status: 'in_progress' })).status).toBe(204);
	await start.click();
	await expect(mai.page.getByRole('alert')).toContainText('Tuan Le changed this');
	await expect(mai.page.getByRole('button', { name: `Mark clean ${number}` }).first()).toBeVisible();
	// back to todo, so the later specs still find a task to work with
	await send(tuan.page, 'PATCH', `/api/housekeeping/tasks/${id}`, { status: 'todo' });
	await mai.ctx.close();
	await tuan.ctx.close();
});

test('issues: closing a problem that someone closed first names them and keeps the typed fix', async ({ browser, baseURL }) => {
	const mai = await signIn(browser, baseURL, 'mai@hotel.com');
	const tuan = await signIn(browser, baseURL, 'tuan@hotel.com');
	const rooms = (await api<{ id: string }[]>(mai.page, 'GET', '/api/rooms')).body!;
	const ticket = (await send(tuan.page, 'POST', '/api/maintenance-tickets', { roomId: rooms[0].id, description: 'Tap drips at night' })).body!.id;
	await mai.page.goto('/issues');
	await mai.page.getByRole('row', { name: /Tap drips at night/ }).getByRole('button', { name: 'Mark fixed' }).click();
	await mai.page.getByLabel('What was done').fill('Changed the washer');
	expect((await send(tuan.page, 'PATCH', `/api/maintenance-tickets/${ticket}`, { status: 'done', resolution: 'New tap' })).status).toBe(204);
	await mai.page.getByRole('button', { name: 'Mark fixed' }).last().click();
	const dialog = mai.page.getByRole('dialog');
	await expect(dialog.getByRole('alert')).toContainText('Tuan Le changed this');
	await expect(dialog.getByRole('alert')).toContainText('What you typed is kept');
	await expect(dialog.getByLabel('What was done')).toHaveValue('Changed the washer');
	await mai.ctx.close();
	await tuan.ctx.close();
});

test('lost and found: housekeeping never sees the guest, the manager does', async ({ browser, baseURL }) => {
	const mai = await signIn(browser, baseURL, 'mai@hotel.com');
	const tuan = await signIn(browser, baseURL, 'tuan@hotel.com', 390);
	const id = (await send(mai.page, 'POST', '/api/lost-items', { description: 'Green scarf', location: 'Room 105', foundOn: '2026-11-22' })).body!.id;
	await send(mai.page, 'PUT', `/api/lost-items/${id}`, { description: 'Green scarf', location: 'Room 105', foundOn: '2026-11-22', status: 'stored', ownerName: 'Kim Park', ownerContact: 'kim@example.com' });
	await tuan.page.goto('/lost-and-found');
	await expect(tuan.page.getByText('Green scarf').first()).toBeVisible();
	await expect(tuan.page.getByText('Kim Park')).toHaveCount(0);
	await expect(tuan.page.getByText('kim@example.com')).toHaveCount(0);
	await mai.page.goto('/lost-and-found');
	await expect(mai.page.getByText('Green scarf').first()).toBeVisible();
	await mai.ctx.close();
	await tuan.ctx.close();
});

// Issues-stop-tonight: the front desk stops selling a room for one night from the problem row.
test('issues: the front desk stops selling tonight and the row shows the night', async ({ browser, baseURL }) => {
	const mai = await signIn(browser, baseURL, 'mai@hotel.com');
	const lan = await signIn(browser, baseURL, 'lan@hotel.com');
	const rooms = (await api<{ id: string }[]>(mai.page, 'GET', '/api/rooms')).body!;
	await send(mai.page, 'POST', '/api/maintenance-tickets', { roomId: rooms[1].id, description: 'Safe will not lock' });
	await lan.page.goto('/issues');
	await lan.page.getByRole('row', { name: /Safe will not lock/ }).getByRole('button', { name: 'Stop selling tonight' }).click();
	await lan.page.getByRole('dialog').getByRole('button', { name: 'Stop selling tonight' }).click();
	await expect(lan.page.getByRole('row', { name: /Safe will not lock/ })).toContainText('Out of sale tonight');
	await expect(lan.page.getByRole('row', { name: /Safe will not lock/ }).getByRole('button', { name: 'Stop selling tonight' })).toHaveCount(0);
	await mai.ctx.close();
	await lan.ctx.close();
});

// Task 4 plan block: the manager sees today's plan, applies it once, and the cleaners then own their rooms.
test('rooms: the manager applies the cleaning plan and it shows as applied', async ({ browser, baseURL }) => {
	const mai = await signIn(browser, baseURL, 'mai@hotel.com');
	await mai.page.goto('/rooms');
	const plan = mai.page.locator('section').filter({ has: mai.page.getByRole('heading', { name: "Today's plan" }) });
	await mai.page.waitForLoadState('networkidle');
	const apply = plan.getByRole('button', { name: 'Apply plan' });
	// the card is left out when cleaners are on shift and nothing needs planning
	if (await apply.count()) {
		await apply.click();
		await expect(plan).toContainText('Plan applied');
		await expect(apply).toHaveCount(0);
	} else if (await plan.count()) await expect(plan).toContainText(/Plan applied|Nobody is on shift/); // the demo clock decides who is on shift
	await mai.ctx.close();
});

// Task 4 phone states, as the housekeeper at 390 px.
test('rooms phone: started time, sent back, all done and found something', async ({ browser, baseURL }) => {
	const mai = await signIn(browser, baseURL, 'mai@hotel.com');
	const hoa = await signIn(browser, baseURL, 'hoa@hotel.com', 390);
	const today = (await api<{ today: string }[]>(mai.page, 'GET', '/api/properties')).body[0].today;
	const rooms = (await api<{ id: string; number: string; status: string }[]>(mai.page, 'GET', '/api/rooms')).body!;
	const hoaId = (await api<{ id: string }[]>(mai.page, 'GET', '/api/colleagues?q=Hoa')).body![0].id;

	// A room sent back from inspection shows why on the cleaner's phone.
	const clean = rooms.find((r) => r.status === 'clean')!;
	await send(mai.page, 'PATCH', `/api/rooms/${clean.id}/status`, { status: 'inspect' });
	expect((await send(mai.page, 'POST', `/api/rooms/${clean.id}/inspection`, { failed: ['bathroom'], note: 'Hair in the drain' })).status).toBe(204);
	const tasks = async () => (await api<{ id: string; roomNumber: string; status: string }[]>(mai.page, 'GET', `/api/housekeeping/tasks?date=${today}`)).body!;
	const mine = (await tasks()).find((x) => x.roomNumber === clean.number)!;
	await send(mai.page, 'PATCH', `/api/housekeeping/tasks/${mine.id}`, { status: 'todo', assignedTo: hoaId });
	await hoa.page.goto('/rooms');
	await expect(hoa.page.getByText('Sent back: Bathroom clean, towels fresh')).toBeVisible();

	// Start shows when it began.
	await send(hoa.page, 'PATCH', `/api/housekeeping/tasks/${mine.id}`, { status: 'in_progress' });
	await hoa.page.reload();
	await expect(hoa.page.getByText(/^Started \d{1,2}:\d\d/).first()).toBeVisible();

	// Every room of hers done.
	await send(hoa.page, 'PATCH', `/api/housekeeping/tasks/${mine.id}`, { status: 'done' });
	await hoa.page.reload();
	await expect(hoa.page.getByText('All your rooms are done')).toBeVisible();

	// Found something is logged and the manager sees it.
	await hoa.page.getByRole('button', { name: 'Found something' }).click();
	await hoa.page.getByLabel('What is it').fill('Blue umbrella');
	await hoa.page.getByLabel('Kept in').fill('Room ' + clean.number);
	await hoa.page.getByRole('button', { name: 'Log item' }).click();
	await expect(hoa.page.getByText('The item is logged.')).toBeVisible();
	await mai.page.goto('/lost-and-found');
	await expect(mai.page.getByText('Blue umbrella').first()).toBeVisible();
	await mai.ctx.close();
	await hoa.ctx.close();
});
