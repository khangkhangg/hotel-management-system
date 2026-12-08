import { expect, test, type Page } from '@playwright/test';
import { addDays, api, book, hotelToday, personPage } from './auto-helpers';

type Task = { id: string; roomId: string; roomNumber: string; status: string };

/** A room with a cleaning task today: a guest books, arrives and leaves the same day. Returns its number. */
async function roomToClean(mgr: Page, guest: string, roomIndex: number) {
	const today = await hotelToday(mgr);
	const id = await book(mgr, guest, today, addDays(today, 1));
	const types = (await api<{ id: string }[]>(mgr, 'GET', '/api/room-types')).body;
	const rooms = (await api<{ id: string; number: string; roomTypeId: string }[]>(mgr, 'GET', '/api/rooms')).body.filter((r) => r.roomTypeId === types[0].id);
	const room = rooms[rooms.length - 2 - roomIndex];
	expect((await api(mgr, 'POST', `/api/reservations/${id}/assign`, { roomId: room.id })).status).toBe(204);
	expect((await api(mgr, 'POST', `/api/reservations/${id}/check-in`)).status).toBe(204);
	expect((await api(mgr, 'POST', `/api/reservations/${id}/check-out`)).status).toBe(204);
	return room;
}

const tasks = async (mgr: Page) => (await api<Task[]>(mgr, 'GET', `/api/housekeeping/tasks?date=${await hotelToday(mgr)}`)).body;

test('housekeeping keeps working with no signal: taps wait, show the count, and are sent when the connection is back', async ({ browser, baseURL }) => {
	test.setTimeout(180_000);
	const mgr = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	const tuan = await personPage(browser, baseURL, 'tuan@hotel.com');
	try {
		const room = await roomToClean(mgr.page, 'Olive Offline', 0);
		const page = tuan.page;
		await page.goto('/rooms');
		await expect(page.getByRole('button', { name: `Start ${room.number}` })).toBeVisible();
		// the worker is in charge and holds the files and the lists: the screen says so
		await expect(page.locator('html[data-offline-ready="true"]')).toBeAttached({ timeout: 60_000 });

		await tuan.ctx.setOffline(true);
		await expect(page.getByText('Offline. This is the list from your last visit.')).toBeVisible();
		await page.getByRole('button', { name: `Start ${room.number}` }).click();
		await page.getByRole('button', { name: `Mark clean ${room.number}` }).click();
		await expect(page.getByText('Offline, 2 changes waiting')).toBeVisible();

		// closing and opening the screen with no signal still shows the list and what is waiting
		await page.reload();
		await expect(page.getByText('Offline, 2 changes waiting')).toBeVisible();
		await expect(page.getByRole('listitem').filter({ hasText: new RegExp(`${room.number}.*Done`) })).toBeVisible(); // the waiting taps already show on the list
		expect((await tasks(mgr.page)).find((t) => t.roomNumber === room.number)?.status).toBe('todo'); // nothing reached the server

		await tuan.ctx.setOffline(false);
		await expect(page.getByText('Changes sent: 2 of 2.')).toBeVisible({ timeout: 30_000 });
		await expect.poll(async () => (await tasks(mgr.page)).find((t) => t.roomNumber === room.number)?.status).toBe('done');
		await expect(page.getByText('Offline, 2 changes waiting')).toHaveCount(0);
		await page.getByRole('button', { name: 'Dismiss' }).click();
		await expect(page.getByText('Changes sent: 2 of 2.')).toHaveCount(0);
	} finally {
		await mgr.ctx.close();
		await tuan.ctx.close();
	}
});

test('a change the server refuses is reported and the others still go', async ({ browser, baseURL }) => {
	test.setTimeout(180_000);
	const mgr = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	const tuan = await personPage(browser, baseURL, 'tuan@hotel.com');
	try {
		const room = await roomToClean(mgr.page, 'Rita Refused', 1);
		const page = tuan.page;
		await page.goto('/rooms');
		await expect(page.getByRole('button', { name: `Start ${room.number}` })).toBeVisible();
		const task = (await tasks(mgr.page)).find((t) => t.roomNumber === room.number)!;
		await page.evaluate(async (taskId) => {
			const me = (await (await fetch('/api/me')).json()) as { user: { id: string } };
			// a waiting change for a task that is gone, then the real one
			const bad = { id: 'x1', kind: 'task', method: 'PATCH', path: '/api/housekeeping/tasks/0191a2b3-0000-7000-8000-000000000000', body: { status: 'done' }, room: '999', label: 'Mark clean' };
			const good = { id: 'x2', kind: 'task', method: 'PATCH', path: `/api/housekeeping/tasks/${taskId}`, body: { status: 'done' }, room: '1', label: 'Mark clean' };
			localStorage.setItem(`hotel.offline.queue.${me.user.id}`,JSON.stringify([bad, good]));
		}, task.id);
		await page.reload();
		await expect(page.getByText('Changes sent: 1 of 2.')).toBeVisible({ timeout: 30_000 });
		await expect(page.getByText('Not applied: Room 999: Mark clean.')).toBeVisible();
		expect((await tasks(mgr.page)).find((t) => t.roomNumber === room.number)?.status).toBe('done');
	} finally {
		await mgr.ctx.close();
		await tuan.ctx.close();
	}
});

test('do not disturb and refused service are set from the room and the front desk sees them', async ({ browser, baseURL }) => {
	test.setTimeout(180_000);
	const mgr = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	const tuan = await personPage(browser, baseURL, 'tuan@hotel.com');
	try {
		const room = await roomToClean(mgr.page, 'Dee Disturb', 2);
		await tuan.page.goto('/rooms');
		// On a phone the room opens on a tap and the service choices wait in it.
		const setService = async (label: string) => {
			await tuan.page.getByRole('button', { name: new RegExp(`^${room.number} `) }).click();
			await tuan.page.getByRole('dialog', { name: `Room ${room.number}` }).getByRole('button', { name: label }).click();
		};
		await setService('Do not disturb');
		await expect(tuan.page.getByText('Do not disturb').locator('visible=true').first()).toBeVisible();
		await expect(tuan.page.getByRole('button', { name: `Start ${room.number}` })).toHaveCount(0); // nothing to do while the sign is on the door
		await mgr.page.goto('/rooms');
		await expect(mgr.page.getByText('Do not disturb').locator('visible=true').first()).toBeVisible();
		await setService('Refused service');
		await expect(tuan.page.getByText('Refused service').locator('visible=true').first()).toBeVisible();
		await setService('Normal service');
		await expect(tuan.page.getByRole('button', { name: `Start ${room.number}` })).toBeVisible();
	} finally {
		await mgr.ctx.close();
		await tuan.ctx.close();
	}
});

test('a room that needs inspection has a checklist: all ticked passes it, anything left sends it back', async ({ browser, baseURL }) => {
	test.setTimeout(180_000);
	const mgr = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	const tuan = await personPage(browser, baseURL, 'tuan@hotel.com');
	try {
		const room = await roomToClean(mgr.page, 'Ines Inspect', 3);
		const setStatus = (s: string) => api(mgr.page, 'PATCH', `/api/rooms/${room.id}/status`, { status: s });
		const roomStatus = async () => ((await api<{ id: string; status: string }[]>(mgr.page, 'GET', '/api/rooms')).body.find((r) => r.id === room.id) as { status: string }).status;
		await setStatus('inspect');
		const page = tuan.page;
		await page.goto('/rooms');
		await page.getByRole('button', { name: `Inspect room ${room.number}` }).click();
		const send = page.getByRole('button', { name: /^Send back to cleaning \(5 to fix\)$/ });
		await expect(send).toBeVisible();
		for (const item of ['Bed made, linen fresh', 'Bathroom clean, towels fresh', 'Floor and surfaces clean', 'Supplies and minibar stocked']) { await page.getByText(item, { exact: true }).click(); await expect(page.getByLabel(item)).toBeChecked(); }
		await expect(page.getByRole('button', { name: 'Send back to cleaning (1 to fix)' })).toBeVisible();
		await page.getByRole('button', { name: 'Send back to cleaning (1 to fix)' }).click();
		await expect(page.getByText(`Room ${room.number} goes back to cleaning.`)).toBeVisible();
		expect(await roomStatus()).toBe('dirty');

		await setStatus('inspect');
		await page.reload();
		await page.getByRole('button', { name: `Inspect room ${room.number}` }).click();
		for (const item of ['Bed made, linen fresh', 'Bathroom clean, towels fresh', 'Floor and surfaces clean', 'Supplies and minibar stocked', 'Lights, TV and air conditioning work']) { await page.getByText(item, { exact: true }).click(); await expect(page.getByLabel(item)).toBeChecked(); }
		await page.getByRole('button', { name: 'Pass inspection' }).click();
		await expect(page.getByText(`Room ${room.number} passed and is clean.`)).toBeVisible();
		expect(await roomStatus()).toBe('clean');
	} finally {
		await mgr.ctx.close();
		await tuan.ctx.close();
	}
});
