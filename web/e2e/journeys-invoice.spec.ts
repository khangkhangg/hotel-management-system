import { expect, test, type Browser } from '@playwright/test';
import { api, personPage } from './auto-helpers';
import { countActs, expectWithin, resetActs } from './budget';
import { expectCleanScreen, stayFromToday } from './journey-checks';

// O2 and OP5: a paid stay gets a tax invoice. The legal invoice is made in the provider's portal,
// so the desk types its number and series. The front desk works at a 1280 wide desk screen.
const desk = { width: 1280, height: 900 };

async function sellerSet(browser: Browser, baseURL: string | undefined) {
	const owner = await personPage(browser, baseURL, 'owner@hotel.com', desk);
	try {
		const res = await api(owner.page, 'PUT', '/api/invoice-settings', { legalName: 'Sunrise Hotel Co', taxCode: '0312345678', address: '1 Le Loi, District 1', vatPercent: 8 });
		expect(res.status).toBe(204);
	} finally {
		await owner.ctx.close();
	}
}

test('O2-invoice: the front desk issues an invoice for a paid stay in 3 actions plus typing, then prints it', async ({ browser, baseURL }) => {
	await sellerSet(browser, baseURL);
	const lan = await personPage(browser, baseURL, 'lan@hotel.com', desk);
	const page = lan.page;
	try {
		const id = await stayFromToday(page, 'Journey Oinvoice', 1, { paid: true });
		await countActs(page);
		await page.goto(`/calendar?reservation=${id}`);
		await resetActs(page);
		const panel = page.getByRole('dialog', { name: /Journey Oinvoice/ });
		await panel.getByRole('button', { name: /^Money/ }).click();
		await panel.getByRole('button', { name: 'Issue invoice' }).click();
		const form = page.getByRole('dialog', { name: 'Issue invoice' });
		await expect(form.getByLabel('Buyer name')).toHaveValue('Journey Oinvoice');
		await expect(form.getByText('with 8% VAT included')).toBeVisible();
		await form.getByLabel('Buyer tax code (optional)').fill('0101234567');
		await form.getByLabel('Provider number').fill('00000042');
		await form.getByLabel('Series').fill('C26TAA');
		await form.getByRole('button', { name: 'Issue invoice' }).click();
		await expect(panel.getByRole('link', { name: 'Print' })).toBeVisible();
		await expect(panel.getByText('C26TAA 00000042')).toBeVisible();
		await expectWithin(page, 3, 'O2-invoice');

		await panel.getByRole('link', { name: 'Print' }).click();
		await expect(page.getByRole('heading', { name: /^Tax invoice \d{6}$/ })).toBeVisible();
		await expect(page.getByText('Sunrise Hotel Co')).toBeVisible();
		await expect(page.getByText('VAT 8%')).toBeVisible();
		await expectCleanScreen(page, 'O2-invoice print');
		// On paper only the invoice shows: no menu, no top bar.
		await page.emulateMedia({ media: 'print' });
		await expect(page.locator('.sidebar')).toBeHidden();
		await expect(page.locator('.topbar')).toBeHidden();
		await expect(page.getByRole('heading', { name: /^Tax invoice/ })).toBeVisible();
	} finally {
		await lan.ctx.close();
	}
});

const longest = 'ệ'.repeat(300); // the 300-character cap, 900 bytes

test('O2-void: a manager finds an invoice in Money and voids it with a reason; the desk cannot void', async ({ browser, baseURL }) => {
	await sellerSet(browser, baseURL);
	const lan = await personPage(browser, baseURL, 'lan@hotel.com', desk);
	let id = '';
	try {
		id = await stayFromToday(lan.page, 'Journey Ovoid', 1, { paid: true });
		await lan.page.goto(`/calendar?reservation=${id}`);
		const panel = lan.page.getByRole('dialog', { name: /Journey Ovoid/ });
		await panel.getByRole('button', { name: /^Money/ }).click();
		await panel.getByRole('button', { name: 'Issue invoice' }).click();
		const form = lan.page.getByRole('dialog', { name: 'Issue invoice' });
		await form.getByLabel('Provider number').fill('00000077');
		await form.getByLabel('Series').fill('C26TAA');
		await form.getByRole('button', { name: 'Issue invoice' }).click();
		await expect(panel.getByRole('link', { name: 'Print' })).toBeVisible();
		await expect(panel.getByRole('button', { name: 'Void invoice' })).toHaveCount(0);
	} finally {
		await lan.ctx.close();
	}
	const daniel = await personPage(browser, baseURL, 'mai@hotel.com', desk);
	const page = daniel.page;
	try {
		await page.goto('/money/invoices');
		await expect(page.getByRole('heading', { name: 'Invoices', exact: true })).toBeVisible();
		await page.getByLabel('Search invoices').fill('00000077');
		const row = page.getByRole('row', { name: /Journey Ovoid/ });
		await expect(row).toHaveCount(1);
		await expect(row).toContainText('Issued');
		await page.getByRole('button', { name: 'Voided', exact: true }).click();
		await expect(page.getByText('No invoice matches')).toBeVisible();
		await page.getByRole('button', { name: 'Clear all' }).click();
		await expectCleanScreen(page, 'O2-void list');

		await page.goto(`/calendar?reservation=${id}`);
		const panel = page.getByRole('dialog', { name: /Journey Ovoid/ });
		await panel.getByRole('button', { name: /^Money/ }).click();
		await panel.getByRole('button', { name: 'Void invoice' }).click();
		const dialog = page.getByRole('dialog', { name: /^Void invoice/ });
		await expect(dialog.getByRole('button', { name: 'Void invoice' })).toBeDisabled();
		await dialog.getByLabel('Reason for voiding').fill(longest);
		await dialog.getByRole('button', { name: 'Void invoice' }).click();
		await expect(panel.getByRole('button', { name: 'Issue invoice' })).toBeVisible();

		await page.goto('/money/invoices');
		await page.getByRole('button', { name: 'Voided', exact: true }).click();
		await expect(page.getByRole('row', { name: /Journey Ovoid/ })).toContainText('Voided');
		await page.getByRole('row', { name: /Journey Ovoid/ }).getByRole('button').first().click();
		await expect(page.getByText('Voided: ' + longest)).toBeVisible();
		// The longest reason (300 characters, no spaces) must not push the detail or the page sideways.
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)).toBe(true);
	} finally {
		await daniel.ctx.close();
	}
});
