import { expect, test } from '@playwright/test';
import { api, personPage } from './auto-helpers';
import { stayForTablet } from './checkin-checks';
import { expectCleanScreen } from './journey-checks';

const guestWords = { reg: (k: string) => new RegExp(`^${k}`) };

test('CK1: the owner turns self check-in on and pairs a tablet, a guest checks in 2 people, the desk finishes it, and removing the tablet unpairs it', async ({ browser, baseURL }) => {
	test.setTimeout(300_000);
	const owner = await personPage(browser, baseURL, 'owner@hotel.com', { width: 1280, height: 900 });
	const desk = await personPage(browser, baseURL, 'lan@hotel.com', { width: 1280, height: 900 });
	const ctx = await browser.newContext({ baseURL, viewport: { width: 820, height: 1180 } });
	const tablet = await ctx.newPage();
	try {
		await owner.page.request.get('/api/test/clear-limits');
		// the owner turns it on and gets a pairing code
		await owner.page.goto('/setup/kiosk');
		const on = owner.page.getByRole('switch', { name: 'Let guests check in on a tablet' });
		if ((await on.getAttribute('aria-checked')) !== 'true') await on.click();
		await owner.page.getByLabel('House rules').fill('Please leave your room by 12:00.');
		await owner.page.getByRole('button', { name: 'Save', exact: true }).click();
		await expect(owner.page.getByText('Saved')).toBeVisible();
		await owner.page.getByLabel('Tablet name').fill('Lobby iPad CK1');
		await owner.page.getByRole('button', { name: 'Get a pairing code' }).click();
		const code = (await owner.page.locator('[role=status] bdi').first().textContent())!.trim();
		expect(code).toMatch(/^\d{8}$/);

		// a tablet that is not paired asks for the code
		await tablet.goto('/book/main-hotel/kiosk');
		await tablet.getByLabel('Pairing code').fill(code);
		await tablet.getByRole('button', { name: 'Pair this tablet' }).click();
		await expect(tablet.getByRole('button', { name: 'Check in' })).toBeVisible();

		// a guest checks in 2 people
		const stay = await stayForTablet(owner.page, 'ck1');
		await tablet.getByRole('button', { name: 'Check in' }).click();
		await tablet.getByLabel('Booking code').fill(stay.code);
		await tablet.getByLabel('Last name').fill(stay.lastName);
		await tablet.getByRole('button', { name: 'Find my booking' }).click();
		await tablet.getByRole('button', { name: 'Yes, this is mine' }).click();
		for (const [n, name, doc] of [['1', 'Anna Meyer', 'C01X00T47'], ['2', 'Ben Meyer', 'D22']]) {
			const form = tablet.locator('[data-part="id-form"]');
			await form.getByLabel(guestWords.reg('Full name')).fill(name);
			await form.getByLabel(guestWords.reg('Date of birth')).fill('1990-04-02');
			await form.getByLabel(guestWords.reg('Sex')).selectOption('female');
			await form.getByLabel(guestWords.reg('Nationality')).fill('DE');
			await form.getByLabel(guestWords.reg('Document type')).selectOption('passport');
			await form.getByLabel(guestWords.reg('Document number')).fill(doc);
			for (const key of ['Document expiry', 'Visa expiry', 'Date of entry']) if (await form.getByLabel(guestWords.reg(key)).count()) await form.getByLabel(guestWords.reg(key)).fill('2031-01-01');
			for (const key of ['Visa type', 'Port of entry', 'Purpose of stay']) if (await form.getByLabel(guestWords.reg(key)).count()) await form.getByLabel(guestWords.reg(key)).fill('X');
			await tablet.getByRole('button', { name: `Save guest ${n}` }).click();
			await expect(tablet.getByText(name.split(' ')[0]).first()).toBeVisible();
		}
		await tablet.getByRole('button', { name: 'Continue to sign' }).click();
		await tablet.getByLabel('I accept the house rules, and the hotel may keep my details.').check({ force: true });
		const box = (await tablet.locator('canvas[data-part="pad"]').boundingBox())!;
		await tablet.mouse.move(box.x + box.width * 0.2, box.y + box.height * 0.5);
		await tablet.mouse.down();
		await tablet.mouse.move(box.x + box.width * 0.7, box.y + box.height * 0.3, { steps: 6 });
		await tablet.mouse.up();
		await tablet.getByRole('button', { name: 'Sign and continue' }).click();
		const pay = tablet.getByRole('button', { name: 'Pay at the desk' });
		const done = tablet.getByRole('heading', { name: 'Show your passport at the desk' });
		await expect(pay.or(done)).toBeVisible(); // nothing due skips Pay
		if (await pay.isVisible()) await pay.click();
		await expect(done).toBeVisible();

		// the desk sees them wait, reads the signature, verifies each guest and checks in
		await desk.page.goto('/today');
		await expect(desk.page.getByText('Tablet check-ins')).toBeVisible();
		await desk.page.getByRole('button', { name: new RegExp(stay.code) }).click();
		await expect(desk.page.getByRole('dialog').getByText('Please leave your room by 12:00.')).toBeVisible();
		const reservation = (await api<{ id: string; code: string }[]>(desk.page, 'GET', `/api/reservations?q=${stay.code}`)).body.find((r) => r.code === stay.code)!.id;
		const people = (await api<{ people: { id: string; documentNumber: string; fullName: string }[] }>(desk.page, 'GET', `/api/reservations/${reservation}/registration`)).body.people;
		expect(people).toHaveLength(2);
		for (const p of people) expect((await api(desk.page, 'PUT', `/api/reservations/${reservation}/registration`, { id: p.id, fullName: p.fullName, dateOfBirth: '1990-04-02', sex: 'female', nationality: 'DE', documentType: 'passport', documentNumber: p.documentNumber, documentExpiry: '2031-01-01', visaType: 'X', visaExpiry: '2031-01-01', entryDate: '2031-01-01', portOfEntry: 'X', purposeOfStay: 'X' })).status).toBe(200);
		const rooms = (await api<{ id: string }[]>(desk.page, 'GET', '/api/rooms')).body;
		let assigned = false;
		for (const r of rooms) if (!assigned) assigned = (await api(desk.page, 'POST', `/api/reservations/${reservation}/assign`, { roomId: r.id })).status === 204;
		const folio = (await api<{ folioId: string; balance: number }>(desk.page, 'GET', `/api/reservations/${reservation}/folio`)).body;
		await api(desk.page, 'POST', `/api/folios/${folio.folioId}/payments`, { method: 'cash', amount: folio.balance });
		expect((await api(desk.page, 'POST', `/api/reservations/${reservation}/check-in`)).status).toBe(204);
		await desk.page.reload();
		await expect(desk.page.getByText('Tablet check-ins')).toHaveCount(0);
		await expectCleanScreen(desk.page, 'CK1 today');

		// removing the tablet unpairs it on its next request
		await owner.page.reload();
		await owner.page.getByRole('button', { name: 'Remove Lobby iPad CK1' }).click();
		await owner.page.getByRole('dialog').getByRole('button', { name: 'Remove tablet' }).click();
		await expect(owner.page.getByRole('button', { name: 'Remove Lobby iPad CK1' })).toHaveCount(0);
		await tablet.goto('/book/main-hotel/kiosk');
		await expect(tablet.getByLabel('Pairing code')).toBeVisible();
	} finally {
		await Promise.all([owner.ctx.close(), desk.ctx.close(), ctx.close()]);
	}
});
