import { expect, test } from '@playwright/test';
import { api, personPage } from './auto-helpers';
import { stayFromToday } from './journey-checks';

test('the invoice print page has no sideways scroll at 390 with a very long buyer name, the table scrolls in its own box', async ({ browser, baseURL }) => {
	const owner = await personPage(browser, baseURL, 'owner@hotel.com', { width: 390, height: 900 });
	const lan = await personPage(browser, baseURL, 'lan@hotel.com', { width: 390, height: 900 });
	try {
		expect((await api(owner.page, 'PUT', '/api/invoice-settings', { legalName: 'Sunrise Hotel Co', taxCode: '0312345678', address: '1 Le Loi, District 1', vatPercent: 8 })).status).toBe(204);
		const id = await stayFromToday(lan.page, 'Print Overflow Guest', 2, { paid: true });
		const folio = (await api<{ folioId: string }>(lan.page, 'GET', `/api/reservations/${id}/folio`)).body;
		const buyer = 'Công ty Trách nhiệm hữu hạn Thương mại và Dịch vụ Du lịch Quốc tế Hoàng Gia Phương Nam Sài Gòn Việt Nam';
		const inv = await api<{ id: string }>(lan.page, 'POST', `/api/folios/${folio.folioId}/invoice`, { buyerName: buyer, buyerTaxCode: '0101234567', buyerAddress: '12 Nguyen Hue', externalNumber: String(Date.now()).slice(-8), externalSeries: 'C26TAA' });
		expect(inv.status).toBe(201);
		await lan.page.goto(`/money/invoices/${inv.body.id}/print`);
		await expect(lan.page.getByText('Tax invoice')).toBeVisible();
		const widths = await lan.page.evaluate(() => ({ doc: document.documentElement.scrollWidth, view: window.innerWidth }));
		expect(widths.doc).toBeLessThanOrEqual(widths.view);
	} finally {
		await owner.ctx.close();
		await lan.ctx.close();
	}
});
