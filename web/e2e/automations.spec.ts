import { expect, test, type Page } from '@playwright/test';
import { addRoom, addDays, api, book, hotelToday, personPage } from './auto-helpers';

// The screen is /settings/automations. Until its menu entry is added the layout shows "access denied"
// there, so a run can point at any other path that serves the same page.
const route = '/' + (process.env.AUTOMATIONS_ROUTE ?? 'settings/automations').replace(/^\//, '');

type Reservation = { id: string; status: string };
const status = async (page: Page, id: string) => (await api<Reservation>(page, 'GET', `/api/reservations/${id}`)).body.status;

// The sweeper of the test server runs every 2 seconds and the hotel has other bookings today, so every
// test ends with all three actions off and every automatic no-show taken back.
async function leaveNothingBehind(page: Page) {
	for (const kind of ['no_show', 'room_ready', 'review_request']) await api(page, 'PUT', `/api/automations/${kind}`, { enabled: false });
	const all = (await api<Reservation[]>(page, 'GET', '/api/reservations?limit=500')).body;
	for (const r of all.filter((x) => x.status === 'no_show')) await api(page, 'POST', `/api/reservations/${r.id}/undo`);
}

test('a manager switches an automatic action on and it stays on; the front desk cannot', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const mgr = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	const desk = await personPage(browser, baseURL, 'lan@hotel.com');
	try {
		await mgr.page.goto(route);
		const sw = mgr.page.getByRole('switch', { name: 'Room-ready message' });
		await expect(sw).toHaveAttribute('aria-checked', 'false');
		await sw.click();
		await expect(mgr.page.getByText('Saved.')).toBeVisible();
		await expect(sw).toHaveAttribute('aria-checked', 'true');
		await mgr.page.reload();
		await expect(mgr.page.getByRole('switch', { name: 'Room-ready message' })).toHaveAttribute('aria-checked', 'true');
		expect((await api(desk.page, 'GET', '/api/automations')).status).toBe(403);
		expect((await api(desk.page, 'PUT', '/api/automations/no_show', { enabled: true })).status).toBe(403);
	} finally {
		await leaveNothingBehind(mgr.page);
		await mgr.ctx.close();
		await desk.ctx.close();
	}
});

test('a no-show after the cut-off is written as Automatic, and can be undone', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const mgr = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	try {
		const today = await hotelToday(mgr.page);
		const id = await book(mgr.page, 'Pat Automatic', today, addDays(today, 2));
		// midnight has passed on any day, so the next sweep marks the no-show
		await api(mgr.page, 'PUT', '/api/automations/no_show', { enabled: true, cutoff: '00:00' });
		await expect.poll(() => status(mgr.page, id), { timeout: 30_000 }).toBe('no_show');

		await mgr.page.goto(`/calendar?reservation=${id}`);
		await mgr.page.getByRole('button', { name: 'Notes' }).click();
		await expect(mgr.page.getByText('Automatic marked a no-show')).toBeVisible();
		await mgr.page.getByRole('button', { name: 'Undo' }).click();
		await expect.poll(() => status(mgr.page, id)).toBe('confirmed');
		await expect(mgr.page.getByText('took the booking back')).toBeVisible();

		// the action does not run again for a booking that was taken back
		await mgr.page.waitForTimeout(6000);
		expect(await status(mgr.page, id)).toBe('confirmed');
	} finally {
		await leaveNothingBehind(mgr.page);
		await mgr.ctx.close();
	}
});

test('the room-ready message goes out once when the room is clean, and undo takes it back', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const mgr = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	try {
		const today = await hotelToday(mgr.page);
		const id = await book(mgr.page, 'Rae Ready', today, addDays(today, 1));
		const types = (await api<{ id: string }[]>(mgr.page, 'GET', '/api/room-types')).body;
		const mine = await addRoom(); // a room of its own: earlier specs hold the others
		const rooms = (await api<{ id: string; number: string }[]>(mgr.page, 'GET', '/api/rooms')).body;
		const roomId = rooms.find((r) => r.number === mine)!.id;
		expect((await api(mgr.page, 'POST', `/api/reservations/${id}/assign`, { roomId })).status).toBe(204);
		await api(mgr.page, 'PATCH', `/api/rooms/${roomId}/status`, { status: 'dirty' });
		await api(mgr.page, 'PUT', '/api/automations/room_ready', { enabled: true });
		await mgr.page.waitForTimeout(5000);
		await mgr.page.goto(`/calendar?reservation=${id}`);
		await mgr.page.getByRole('button', { name: 'Notes' }).click();
		await expect(mgr.page.getByText('sent the room-ready message')).toHaveCount(0); // the room is dirty
		await api(mgr.page, 'PATCH', `/api/rooms/${roomId}/status`, { status: 'clean' });
		await expect.poll(async () => (await api<{ items: { action?: string }[] }>(mgr.page, 'GET', `/api/reservations/${id}/thread`)).body.items.filter((i) => i.action === 'reservation.room_ready_sent').length, { timeout: 30_000 }).toBe(1);
		await mgr.page.reload();
		await mgr.page.getByRole('button', { name: 'Notes' }).click();
		await expect(mgr.page.getByText('Automatic sent the room-ready message')).toBeVisible();
		await mgr.page.getByRole('button', { name: 'Undo' }).click();
		await expect(mgr.page.getByText('took back an automatic message')).toBeVisible();
		await mgr.page.waitForTimeout(6000);
		const thread = (await api<{ items: { action?: string }[] }>(mgr.page, 'GET', `/api/reservations/${id}/thread`)).body.items;
		expect(thread.filter((i) => i.action === 'reservation.room_ready_sent')).toHaveLength(1); // not sent again
	} finally {
		await leaveNothingBehind(mgr.page);
		await mgr.ctx.close();
	}
});
