import { expect, test } from '@playwright/test';
import { addDays, api, book, fillDate, hotelToday, personPage } from './auto-helpers';
import { countActs, expectWithin, resetActs } from './budget';
import { expectCleanScreen, stayFromToday } from './journey-checks';

// A one pixel png, the smallest picture the form accepts as the passport photo.
const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==', 'base64');
const tag = () => Date.now().toString(36).slice(-4);

test('F15: the desk registers a foreign guest from the Today row in 3 actions', async ({ browser, baseURL }) => {
	const lan = await personPage(browser, baseURL, 'lan@hotel.com', { width: 1280, height: 900 });
	const page = lan.page;
	try {
		const name = `Journey Freg ${tag()}`;
		const id = await stayFromToday(page, name, 1, { roomIndex: 4 });
		const stay = (await api<{ code: string; guest: { id: string } }>(page, 'GET', `/api/reservations/${id}`)).body;
		expect((await api(page, 'PATCH', `/api/guests/${stay.guest.id}`, { country: 'Germany' })).status).toBe(204);
		await countActs(page);
		await page.goto('/today');
		const row = page.getByRole('row', { name: new RegExp(name) });
		await expect(row.getByText('No registration')).toBeVisible();
		await resetActs(page);

		await row.getByRole('button', { name: new RegExp(name) }).click();
		const panel = page.getByRole('dialog', { name: new RegExp(name) });
		await panel.getByRole('button', { name: 'Documents' }).click();
		await expect(panel.getByText('Not registered')).toBeVisible(); // the record loads and empties the fields
		await panel.getByLabel('Date of birth').fill('1990-04-02');
		await panel.getByLabel('Sex').selectOption('female');
		await panel.getByLabel('Nationality').fill('German');
		await panel.getByLabel('Document number').fill('C01X00T47');
		await panel.getByLabel('Visa type').fill('DN');
		await panel.getByLabel('Document expiry date').fill('2031-01-01');
		await panel.getByLabel('Photo of the document').setInputFiles({ name: 'passport.png', mimeType: 'image/png', buffer: png });
		await panel.getByRole('button', { name: 'Save registration' }).click();
		await expect(panel.getByText('Checked by the desk')).toBeVisible();
		await expectWithin(page, 3, 'F15');
		await expectCleanScreen(page, 'F15');

		// The desk adds a second person and removes that record again.
		await panel.getByLabel('Person', { exact: true }).selectOption({ label: 'Add another person' });
		await panel.getByLabel('Full name *', { exact: true }).or(panel.getByLabel('Full name', { exact: true })).fill('Ben Meyer');
		await panel.getByLabel('Date of birth').fill('1992-05-03');
		await panel.getByLabel('Sex').selectOption('male');
		await panel.getByLabel('Nationality').fill('German');
		await panel.getByLabel('Document number').fill('D22');
		await panel.getByRole('button', { name: 'Save registration' }).click();
		await expect(panel.getByLabel('Person', { exact: true }).locator('option:checked')).toHaveText('Ben Meyer');
		await panel.getByRole('button', { name: 'Remove this person' }).click();
		await page.getByRole('dialog', { name: 'Remove Ben Meyer?' }).getByRole('button', { name: 'Remove this person' }).click();
		await expect(panel.getByLabel('Person', { exact: true }).locator('option', { hasText: 'Ben Meyer' })).toHaveCount(0);

		const saved = (await api<{ people: { documentNumber: string; status: string; room: string }[] }>(page, 'GET', `/api/reservations/${id}/registration`)).body.people[0];
		expect(saved).toMatchObject({ documentNumber: 'C01X00T47', status: 'verified' });
		expect(saved.room).not.toBe('');
		const today = await hotelToday(page);
		const property = (await api<{ id: string }[]>(page, 'GET', '/api/properties')).body[0].id; // the export is a file, so it is not read as JSON
		const csv = await (await page.request.get(`/api/registrations/export?from=${today}&to=${addDays(today, 1)}`, { headers: { 'X-Property-Id': property } })).text();
		expect(csv).toContain(name);
		await page.goto('/today');
		await expect(page.getByRole('row', { name: new RegExp(name) })).toBeVisible();
		await expect(page.getByRole('row', { name: new RegExp(name) }).getByText('No registration')).toHaveCount(0);
	} finally {
		await lan.ctx.close();
	}
});

test.describe('G3', () => {
	test.use({ viewport: { width: 390, height: 844 } });

	test('G3: a guest checks in online from the manage link in 5 actions', async ({ page, browser, baseURL }) => {
		test.setTimeout(120_000);
		const name = `Journey Greg ${tag()}`;
		const email = `${name.toLowerCase().replace(/\W+/g, '.')}@example.com`; // the address the book helper gives the guest
		const lan = await personPage(browser, baseURL, 'lan@hotel.com', { width: 1280, height: 900 });
		let code = '';
		try {
			const today = await hotelToday(lan.page);
			const id = await book(lan.page, name, addDays(today, 3), addDays(today, 5));
			code = (await api<{ code: string }>(lan.page, 'GET', `/api/reservations/${id}`)).body.code;
		} finally {
			await lan.ctx.close();
		}
		await page.goto('/book/main-hotel/manage');
		await page.getByLabel('Booking code').fill(code);
		await page.getByLabel('Email').fill(email);
		await page.getByRole('button', { name: 'Send me the link' }).click();
		await expect(page.getByText(/we have sent a link/)).toBeVisible();
		const link = await (await page.request.get(`/api/test/last-link?email=${encodeURIComponent(email)}`)).text();

		await countActs(page);
		await page.goto(link);
		const row = page.getByRole('button', { name: /Check in online/ });
		await expect(row).toContainText('Not started');
		await expect(page.getByLabel('Full name *', { exact: true })).toHaveCount(0);
		await row.click();
		await resetActs(page);

		// The Send bar stays on screen at the bottom while the form scrolls, and the page never scrolls sideways.
		const send = page.getByRole('button', { name: 'Send registration' });
		const box = await send.boundingBox();
		expect(box && box.y + box.height <= 844).toBe(true);
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)).toBe(true);
		await page.getByLabel('Full name *', { exact: true }).fill(name);
		await fillDate(page, 'Date of birth', '1990-04-02');
		await page.getByLabel('Sex').selectOption('female');
		await page.getByLabel('Nationality').fill('German');
		await page.getByLabel('Document number').fill('C01X00T47');
		await page.getByLabel('Expected arrival time').fill('15:30');
		await page.getByLabel('Requests for the hotel').fill('Quiet room');
		await page.getByLabel('Photo of the document').setInputFiles({ name: 'passport.png', mimeType: 'image/png', buffer: png });
		await page.getByLabel('Type your full name to sign').fill(name);
		await page.getByRole('button', { name: 'Send registration' }).click();
		await expect(row).toContainText('Received');
		await row.click();
		await expect(page.getByText('We have your registration')).toBeVisible();
		await expect(page.getByText('People registered: 1')).toBeVisible();
		await expect(page.getByText('for 30 days after check-out')).toBeVisible();
		await expectWithin(page, 5, 'G3');
		await expectCleanScreen(page, 'G3');

		// A second guest of the same booking gets an own record.
		await page.getByRole('button', { name: 'Add another person' }).click();
		await page.getByLabel('Full name *', { exact: true }).fill('Ben Meyer');
		await fillDate(page, 'Date of birth', '1992-05-03');
		await page.getByLabel('Sex').selectOption('male');
		await page.getByLabel('Nationality').fill('German');
		await page.getByLabel('Document number').fill('D22');
		await page.getByRole('button', { name: 'Send registration' }).click();
		await row.click();
		await expect(page.getByText('People registered: 2')).toBeVisible();

		// The desk sees it as received, ready to check.
		const desk = await personPage(browser, baseURL, 'lan@hotel.com', { width: 1280, height: 900 });
		try {
			const row = (await api<{ id: string; code: string }[]>(desk.page, 'GET', `/api/reservations?q=${code}`)).body.find((r) => r.code === code);
			const saved = (await api<{ people: { status: string; arrivalTime: string }[] }>(desk.page, 'GET', `/api/reservations/${row?.id}/registration`)).body.people[0];
			expect(saved).toMatchObject({ status: 'received', arrivalTime: '15:30' });
		} finally {
			await desk.ctx.close();
		}
	});
});
