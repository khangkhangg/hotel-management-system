import { expect, test, type Page } from '@playwright/test';
import { api } from './auto-helpers';
import { stayFromToday } from './journey-checks';

async function loginAs(page: Page, email: string) {
	expect((await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`)).status()).toBe(204);
}

async function openGuest(page: Page, name: string) {
	await page.goto('/guests');
	await page.getByRole('searchbox', { name: 'Search by name, email or phone' }).fill(name);
	await page.getByRole('button', { name }).click();
	return page.getByRole('dialog', { name });
}

async function careGuest(page: Page, name: string, opts: { roomIndex?: number }) {
	const id = await stayFromToday(page, name, 1, opts);
	const guest = (await api<{ guest: { id: string } }>(page, 'GET', `/api/reservations/${id}`)).body.guest.id;
	expect((await api(page, 'PATCH', `/api/guests/${guest}`, { careNeeds: 'Feather-free pillows' })).status).toBe(204);
}

test('the desk passes care needs to housekeeping and the room list shows them', async ({ browser, baseURL }) => {
	const tag = Date.now().toString(36).slice(-4);
	const name = `Care Task ${tag}`;
	const lan = await browser.newContext({ baseURL });
	const hoa = await browser.newContext({ baseURL });
	try {
		const page = await lan.newPage();
		await loginAs(page, 'lan@hotel.com');
		await careGuest(page, name, { roomIndex: 9 });
		const panel = await openGuest(page, name);
		await panel.getByRole('button', { name: 'Tell housekeeping' }).click();
		await expect(page.getByText(/Housekeeping will see this for room \d+/)).toBeVisible();

		const hp = await hoa.newPage();
		await loginAs(hp, 'hoa@hotel.com');
		await hp.goto('/rooms');
		await expect(hp.getByText('Guest needs: Feather-free pillows').locator('visible=true')).toBeVisible();
	} finally {
		await lan.close();
		await hoa.close();
	}
});

test('a guest with no room yet cannot be passed on, and a guest with no care needs has no button', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	const tag = Date.now().toString(36).slice(-4);
	const waiting = `Care Wait ${tag}`;
	await careGuest(page, waiting, {});
	let panel = await openGuest(page, waiting);
	await panel.getByRole('button', { name: 'Tell housekeeping' }).click();
	await expect(panel.getByRole('alert')).toHaveText('This guest has no room yet. Give the stay a room, then try again.');
	await page.keyboard.press('Escape');

	const plain = `Care None ${tag}`;
	await stayFromToday(page, plain, 1);
	panel = await openGuest(page, plain);
	await expect(panel.getByRole('button', { name: 'Tell housekeeping' })).toHaveCount(0);
});
