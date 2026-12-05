import { chromium } from '@playwright/test';
// Makes demo data for the Money screens: seller details and one issued invoice (needs a paid stay).
const b = await chromium.launch({ channel: 'msedge' });
const ctx = await b.newContext({ baseURL: 'http://127.0.0.1:5814', viewport: { width: 1280, height: 900 } });
const page = await ctx.newPage();
const tok = (await (await page.request.get('/api/csrf')).json()).token;
await page.request.post('/api/demo/login', { data: { role: 'owner' }, headers: { 'X-CSRF-Token': tok } });
await page.goto('/money/invoices');
await page.getByRole('button', { name: 'Seller details', exact: true }).click();
await page.getByLabel('Legal name').fill('Hotel Riverside Da Nang Joint Stock Company');
await page.getByLabel('Tax code').fill('0401234567');
await page.getByLabel('Address').fill('12 Bach Dang, Hai Chau, Da Nang');
await page.getByRole('button', { name: 'Save seller details' }).click();
await page.waitForTimeout(1000);
const wait = page.waitForResponse((r) => r.url().includes('/api/payments?'));
await page.goto('/money/payments');
const pays = await (await wait).json();
const ids = [...new Set(pays.payments.filter((p) => p.status === 'paid').map((p) => p.reservationId))].slice(0, Number(process.argv[2] ?? 1));
for (const id of ids) {
	await page.goto(`/calendar?reservation=${id}`);
	await page.waitForTimeout(1500);
	await page.getByRole('tab', { name: /Money/ }).click().catch(() => page.getByRole('button', { name: /Money/ }).first().click());
	await page.waitForTimeout(600);
	await page.getByRole('button', { name: /Issue invoice/ }).first().click();
	await page.waitForTimeout(800);
	console.log(id, (await page.locator('body').innerText()).split('\n').filter((x) => /nvoice|seller|buyer/i.test(x)).slice(0, 12));
	await page.getByLabel('Provider number').fill(`INV${Math.floor(Math.random() * 90000 + 10000)}`);
	await page.getByLabel('Series').fill('C26TAA');
	await page.getByRole('button', { name: 'Issue invoice' }).last().click();
	await page.waitForTimeout(1200);
}
await b.close();
