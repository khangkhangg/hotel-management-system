import { expect, test } from '@playwright/test';
import { api, personPage } from './auto-helpers.ts';

test.skip(process.env.HOTEL_DEMO !== '1', 'needs the demo hotel (HOTEL_DEMO=1)');

// Issues-escalated and Waiting for you: the owner sees what nobody took in for 30 minutes (the demo has one, a day old).
test('issues: the owner sees a problem nobody took in and takes it in', async ({ browser, baseURL }) => {
	const owner = await personPage(browser, baseURL, 'owner@hotel.com', { width: 1280, height: 900 });
	await owner.page.goto('/issues');
	const waiting = owner.page.getByRole('region', { name: 'Waiting for you' });
	await expect(waiting).toBeVisible();
	await expect(waiting.getByText('Water leaking under the bathroom sink.')).toBeVisible();
	await waiting.getByRole('button', { name: /I am on it/ }).click();
	await expect(waiting).toHaveCount(0);
	await owner.ctx.close();

	// the front desk never gets the block, only the word on the row
	const lan = await personPage(browser, baseURL, 'lan@hotel.com', { width: 1280, height: 900 });
	await lan.page.goto('/issues');
	await expect(lan.page.getByRole('region', { name: 'Waiting for you' })).toHaveCount(0);
	await lan.ctx.close();
});

// Issues-hold: the row says who stopped the night.
test('issues: the row says who stopped selling tonight', async ({ browser, baseURL }) => {
	const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	const lan = await personPage(browser, baseURL, 'lan@hotel.com', { width: 1280, height: 900 });
	const rooms = (await api<{ id: string }[]>(mai.page, 'GET', '/api/rooms')).body;
	const ticket = (await api<{ id: string }>(mai.page, 'POST', '/api/maintenance-tickets', { roomId: rooms[2].id, description: 'Window will not close' })).body.id;
	await lan.page.goto('/issues');
	const row = lan.page.getByRole('row', { name: /Window will not close/ });
	await row.getByRole('button', { name: 'Stop selling tonight' }).click();
	await lan.page.getByRole('dialog').getByRole('button', { name: 'Stop selling tonight' }).click();
	await expect(row).toContainText('Out of sale tonight');
	await expect(row).toContainText('Stopped by Lan');
	// closing the problem gives the night back, so the booking specs still find the room
	expect((await api(mai.page, 'PATCH', `/api/maintenance-tickets/${ticket}`, { status: 'done', resolution: 'Closed' })).status).toBe(204);
	await mai.ctx.close();
	await lan.ctx.close();
});
