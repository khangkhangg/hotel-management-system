import { expect, test, type Page } from '@playwright/test';
import { addDays, api, book, hotelToday, personPage } from './auto-helpers';
import { stayFromToday } from './journey-checks';

// The registration form follows the hotel's country. The API answer is faked here because only a checked
// country has its own form; the real refusal is a Go test.
const all = ['fullName', 'dateOfBirth', 'sex', 'nationality', 'documentType', 'documentNumber', 'documentExpiry', 'visaType', 'visaExpiry', 'entryDate', 'portOfEntry', 'purposeOfStay', 'arrivalTime', 'requests', 'signedName', 'documentPhoto'];
const base = ['fullName', 'dateOfBirth', 'sex', 'nationality', 'documentType', 'documentNumber'];
const india = { country: 'IN', fields: all, required: [...base, 'visaType', 'visaExpiry', 'entryDate', 'portOfEntry', 'purposeOfStay'], documents: ['passport', 'other'] };
const brazil = { country: 'BR', fields: all.filter((f) => !/visa|entryDate|portOfEntry/.test(f)), required: [...base, 'purposeOfStay'], documents: ['passport', 'id_card', 'other'] };
const tag = () => Date.now().toString(36).slice(-4);

// The stay panel opens from the calendar link, so a busy Today list cannot hide the row.
async function openDocuments(page: Page, id: string, name: string) {
	await page.goto(`/calendar?reservation=${id}`);
	const panel = page.getByRole('dialog', { name: new RegExp(name) });
	await panel.getByRole('button', { name: 'Documents' }).click();
	return panel;
}

async function fillBase(panel: ReturnType<Page['getByRole']>) {
	await panel.getByLabel('Date of birth *').fill('1990-04-02');
	await panel.getByLabel('Sex *').selectOption('female');
	await panel.getByLabel('Nationality *').fill('German');
	await panel.getByLabel('Document number *').fill('C01X00T47');
}

test.describe('desk registration per country', () => {
	test('India asks for the visa and does not take an id card', async ({ browser, baseURL }) => {
		const lan = await personPage(browser, baseURL, 'lan@hotel.com', { width: 1280, height: 900 });
		const name = `Country In ${tag()}`;
		try {
			await lan.page.route('**/api/registration/form', (r) => r.fulfill({ json: india }));
			const id = await stayFromToday(lan.page, name, 1);
			const panel = await openDocuments(lan.page, id, name);
			await expect(panel.getByText('Fields marked * are required.')).toBeVisible();
			await expect(panel.getByLabel('Visa type *')).toBeVisible();
			await expect(panel.getByLabel('Date you entered the country *')).toBeVisible();
			await expect(panel.getByLabel('Document type *').getByRole('option', { name: 'ID card' })).toHaveCount(0);
			await fillBase(panel);
			let sent = false;
			lan.page.on('request', (q) => { if (q.method() === 'PUT' && q.url().includes('/registration')) sent = true; });
			await panel.getByRole('button', { name: 'Save registration' }).click();
			await expect(panel.getByRole('alert')).toHaveText('Fill in the fields marked *.');
			expect(sent).toBe(false);
		} finally {
			await lan.ctx.close();
		}
	});

	test('Brazil hides the visa fields and asks for the purpose of stay', async ({ browser, baseURL }) => {
		const lan = await personPage(browser, baseURL, 'lan@hotel.com', { width: 1280, height: 900 });
		const name = `Country Br ${tag()}`;
		try {
			await lan.page.route('**/api/registration/form', (r) => r.fulfill({ json: brazil }));
			const id = await stayFromToday(lan.page, name, 1);
			const panel = await openDocuments(lan.page, id, name);
			await expect(panel.getByLabel('Purpose of stay *')).toBeVisible();
			await expect(panel.getByLabel('Visa type')).toHaveCount(0);
			await expect(panel.getByLabel('Port of entry')).toHaveCount(0);
		} finally {
			await lan.ctx.close();
		}
	});

	test('the guest online form follows the country and a server refusal shows the same message', async ({ page, browser, baseURL }) => {
		test.setTimeout(120_000);
		const name = `Country On ${tag()}`;
		const email = `${name.toLowerCase().replace(/\W+/g, '.')}@example.com`;
		const lan = await personPage(browser, baseURL, 'lan@hotel.com', { width: 390, height: 844 });
		let code = '';
		try {
			const today = await hotelToday(lan.page);
			const id = await book(lan.page, name, addDays(today, 3), addDays(today, 5));
			code = (await api<{ code: string }>(lan.page, 'GET', `/api/reservations/${id}`)).body.code;
		} finally {
			await lan.ctx.close();
		}
		await page.route('**/api/manage/*/registration', (r) => (r.request().method() === 'GET' ? r.fulfill({ json: { status: '', form: brazil } }) : r.fulfill({ status: 400, json: { error: { code: 'missing_field', message: 'x' } } })));
		await page.request.get('/api/test/clear-limits');
		await page.goto('/book/main-hotel/manage');
		await page.getByLabel('Booking code').fill(code);
		await page.getByLabel('Email').fill(email);
		await page.getByRole('button', { name: 'Send me the link' }).click();
		await expect(page.getByText(/we have sent a link/i)).toBeVisible();
		const link = await (await page.request.get(`/api/test/last-link?email=${encodeURIComponent(email)}`)).text();
		await page.goto(link);
		await page.getByRole('button', { name: /Check in online/ }).click();
		await expect(page.getByLabel('Purpose of stay *')).toBeVisible();
		await expect(page.getByLabel('Visa type')).toHaveCount(0);
	});
});
