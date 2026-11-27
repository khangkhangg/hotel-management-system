import { createHmac } from 'node:crypto';
import { createServer, type Server } from 'node:http';
import type { AddressInfo } from 'node:net';
import { expect, test } from '@playwright/test';
import { api, personPage } from './auto-helpers';
import { stayFromToday } from './journey-checks';

// E1: the owner chooses how legal invoices are made, connects it and tests it; the front desk then issues
// an invoice without typing any number, because the provider gives it back.
const desk = { width: 1280, height: 900 };

/** A stand-in for the hotel's invoice endpoint: it checks the signature and numbers the invoices from 900. */
async function endpoint(secret: string): Promise<{ url: string; server: Server; calls: string[] }> {
	const calls: string[] = [];
	const server = createServer((req, res) => {
		const chunks: Buffer[] = [];
		req.on('data', (c) => chunks.push(c));
		req.on('end', () => {
			const body = Buffer.concat(chunks);
			if (req.headers['x-signature'] !== createHmac('sha256', secret).update(body).digest('hex')) {
				res.writeHead(401).end();
				return;
			}
			calls.push(JSON.parse(body.toString()).action);
			res.writeHead(200, { 'content-type': 'application/json' }).end(JSON.stringify({ number: '00000900', series: 'C26TZZ' }));
		});
	});
	await new Promise<void>((ok) => server.listen(0, '127.0.0.1', ok));
	return { url: `http://127.0.0.1:${(server.address() as AddressInfo).port}/invoice`, server, calls };
}

test('E1: the owner connects an invoice provider, tests it, and the desk issues with no typing', async ({ browser, baseURL }) => {
	test.setTimeout(180_000);
	const ep = await endpoint('s3cret-value');
	const owner = await personPage(browser, baseURL, 'owner@hotel.com', desk);
	const lan = await personPage(browser, baseURL, 'lan@hotel.com', desk);
	try {
		await api(owner.page, 'PUT', '/api/invoice-settings', { legalName: 'Sunrise Hotel Co', taxCode: '0312345678', address: '1 Le Loi, District 1', vatPercent: 8 });
		const page = owner.page;
		await page.goto('/setup/invoicing');
		await expect(page.getByRole('heading', { name: 'E-invoicing', level: 1 })).toBeVisible();
		const choices = page.getByRole('radiogroup', { name: 'How invoices are made' });
		for (const name of ['Manual', 'SePay eInvoice', 'Custom endpoint']) await expect(choices.getByRole('radio', { name })).toBeVisible();
		await expect(choices.getByRole('radio', { name: 'Manual' })).toBeChecked();

		await choices.getByRole('radio', { name: 'Custom endpoint' }).check();
		await page.getByLabel('Endpoint address').fill(ep.url);
		await page.getByLabel('Signing secret').fill('s3cret-value');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page.getByText('Saved.')).toBeVisible();
		await page.getByRole('button', { name: 'Test connection' }).click();
		await expect(page.getByRole('status').filter({ hasText: 'The connection works.' })).toBeVisible();
		expect(ep.calls).toEqual(['ping']);

		// the secret stays on the server: after a reload the box is empty and says it is kept
		await page.reload();
		await expect(choices.getByRole('radio', { name: 'Custom endpoint' })).toBeChecked();
		await expect(page.getByLabel('Signing secret')).toHaveValue('');
		await expect(page.getByLabel('Signing secret')).toHaveAttribute('placeholder', 'Saved. Leave blank to keep it.');
		expect(await page.content()).not.toContain('s3cret-value');

		// the front desk is not asked for a number any more
		const deskPage = lan.page;
		const id = await stayFromToday(deskPage, 'Journey Oeinv', 1, { paid: true });
		await deskPage.goto(`/calendar?reservation=${id}`);
		const panel = deskPage.getByRole('dialog', { name: /Journey Oeinv/ });
		await panel.getByRole('button', { name: /^Money/ }).click();
		await panel.getByRole('button', { name: 'Issue invoice' }).click();
		const form = deskPage.getByRole('dialog', { name: 'Issue invoice' });
		await expect(form.getByLabel('Provider number')).toHaveCount(0);
		await form.getByRole('button', { name: 'Issue invoice' }).click();
		await expect(panel.getByText('C26TZZ 00000900')).toBeVisible();
		expect(ep.calls).toEqual(['ping', 'issue']);

		// only the owner can open the setup screen
		await deskPage.goto('/setup/invoicing');
		await expect(deskPage.getByRole('heading', { name: 'You do not have access to this page.' })).toBeVisible();
	} finally {
		expect((await api(owner.page, 'PUT', '/api/invoice-provider', { provider: 'manual', values: {} })).status).toBe(204); // the other journeys type the number by hand
		ep.server.close();
		await owner.ctx.close();
		await lan.ctx.close();
	}
});
