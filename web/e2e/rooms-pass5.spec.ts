import { expect, test, type Browser, type Page } from '@playwright/test';
import { api, personPage } from './auto-helpers.ts';

test.skip(process.env.HOTEL_DEMO !== '1', 'needs the demo hotel (HOTEL_DEMO=1), which has cleaning tasks');

const signIn = (browser: Browser, baseURL: string | undefined, email: string, width = 1280) =>
	personPage(browser, baseURL, email, { width, height: 900 });
const send = (page: Page, method: string, path: string, data: unknown) => api<{ id: string }>(page, method, path, data);
const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGP4z8DwHwAFAAH/iZk9HQAAAABJRU5ErkJggg==', 'base64');

type Task = { id: string; roomNumber: string; status: string };

test('issues: stopping the night says how many rooms of the type are left', async ({ browser, baseURL }) => {
	const mai = await signIn(browser, baseURL, 'mai@hotel.com');
	const lan = await signIn(browser, baseURL, 'lan@hotel.com');
	const rooms = (await api<{ id: string }[]>(mai.page, 'GET', '/api/rooms')).body!;
	await send(mai.page, 'POST', '/api/maintenance-tickets', { roomId: rooms[3].id, description: 'Safe will not lock either' });
	await lan.page.goto('/issues');
	await lan.page.getByRole('row', { name: /Safe will not lock either/ }).getByRole('button', { name: 'Stop selling tonight' }).click();
	await lan.page.getByRole('dialog').getByRole('button', { name: 'Stop selling tonight' }).click();
	await expect(lan.page.getByText(/left tonight \d+ to \d+/)).toBeVisible();
	await mai.ctx.close();
	await lan.ctx.close();
});

test('issues: a housekeeper sees only the problems they reported', async ({ browser, baseURL }) => {
	const mai = await signIn(browser, baseURL, 'mai@hotel.com');
	const tuan = await signIn(browser, baseURL, 'tuan@hotel.com', 390);
	const rooms = (await api<{ id: string }[]>(mai.page, 'GET', '/api/rooms')).body!;
	await send(mai.page, 'POST', '/api/maintenance-tickets', { roomId: rooms[4].id, description: 'Manager only drip' });
	await send(tuan.page, 'POST', '/api/maintenance-tickets', { roomId: rooms[5].id, description: 'Tuan own drip' });
	await tuan.page.goto('/issues');
	await expect(tuan.page.getByText('Tuan own drip').first()).toBeVisible();
	await expect(tuan.page.getByText('Manager only drip')).toHaveCount(0);
	await expect(tuan.page.getByText('The problems you reported')).toBeVisible();
	await mai.ctx.close();
	await tuan.ctx.close();
});

test('rooms phone: finished rooms are listed under Done today, and Found something takes a photo', async ({ browser, baseURL }) => {
	const mai = await signIn(browser, baseURL, 'mai@hotel.com');
	const hoa = await signIn(browser, baseURL, 'hoa@hotel.com', 390);
	const today = (await api<{ today: string }[]>(mai.page, 'GET', '/api/properties')).body[0].today;
	const hoaId = (await api<{ id: string }[]>(mai.page, 'GET', '/api/colleagues?q=Hoa')).body![0].id;
	const tasks = (await api<Task[]>(mai.page, 'GET', `/api/housekeeping/tasks?date=${today}`)).body!.filter((x) => x.status === 'todo');
	await send(mai.page, 'PATCH', `/api/housekeeping/tasks/${tasks[0].id}`, { status: 'done', assignedTo: hoaId });
	await hoa.page.goto('/rooms');
	await expect(hoa.page.getByRole('heading', { name: /^Done today \(\d+\)$/ })).toBeVisible();
	await expect(hoa.page.getByRole('list', { name: /Done today/ }).getByText(tasks[0].roomNumber)).toBeVisible();

	await hoa.page.getByRole('button', { name: 'Found something' }).click();
	await hoa.page.getByLabel('What is it').fill('Red scarf with photo');
	await hoa.page.getByLabel('Kept in').fill('Room ' + tasks[0].roomNumber);
	await hoa.page.getByRole('dialog').locator('input[type=file]').setInputFiles({ name: 'scarf.png', mimeType: 'image/png', buffer: png });
	await hoa.page.getByRole('button', { name: 'Log item' }).click();
	await expect(hoa.page.getByText('The item is logged.')).toBeVisible();
	await expect
		.poll(async () => ((await api<{ description: string; hasPhoto: boolean }[]>(mai.page, 'GET', '/api/lost-items')).body ?? []).find((i) => i.description === 'Red scarf with photo')?.hasPhoto)
		.toBe(true);
	await mai.ctx.close();
	await hoa.ctx.close();
});
