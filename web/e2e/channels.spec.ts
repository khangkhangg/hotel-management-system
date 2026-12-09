import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

// A page that is still fading in fails the contrast check, so the pages here do not animate.
test.use({ reducedMotion: 'reduce' });

test('the setup recommends Channex first and a manager connects through the steps', async ({ page }) => {
	await page.request.get('/api/test/login?email=mai@hotel.com');
	await page.goto('/channels');
	await expect(page.getByRole('heading', { name: 'Channels', level: 1 })).toBeVisible();
	await expect(page.getByRole('radio', { name: /^Channex/ })).toBeChecked();
	await expect(page.getByText('Recommended')).toBeVisible();
	await page.getByRole('list', { name: 'Connection steps' }).getByRole('button', { name: /Step 2/ }).click();
	await page.getByLabel('Your hotel code on their side').fill('PROP-1');
	await page.getByLabel('Name of the server setting that holds the password or key').fill('CHANNEX_KEY');
	await page.getByRole('button', { name: 'Save', exact: true }).first().click();
	await expect(page.getByRole('status')).toHaveText('The connection is saved.');
	await page.getByRole('list', { name: 'Connection steps' }).getByRole('button', { name: /Step 2/ }).click();
	await page.getByRole('button', { name: 'Test the connection' }).click();
	await expect(page.getByText('The connection did not work')).toBeVisible(); // the server has no key under that name
	await page.keyboard.press('Escape');
	await page.getByRole('list', { name: 'Connection steps' }).getByRole('button', { name: /Step 3/ }).click();
	await page.getByRole('button', { name: 'Find matches' }).click();
	await expect(page.getByRole('alert')).toBeVisible(); // nothing to list without a working connection
});

test('a direct OTA is a choice too, and an address that points at the server itself is refused', async ({ page }) => {
	await page.request.get('/api/test/login?email=mai@hotel.com');
	await page.goto('/channels');
	await page.getByRole('radio', { name: /^Agoda/ }).check();
	await page.getByRole('list', { name: 'Connection steps' }).getByRole('button', { name: /Step 2/ }).click();
	await page.getByLabel('Address to connect to').fill('https://127.0.0.1/x');
	await page.getByRole('button', { name: 'Save', exact: true }).first().click();
	await expect(page.getByRole('alert')).toBeVisible();
	await page.getByLabel('Address to connect to').fill('https://ota.example.com/connect');
	await page.getByRole('button', { name: 'Save', exact: true }).first().click();
	await expect(page.getByRole('status')).toHaveText('The connection is saved.');
});

test('Google is a choice and says no bookings come back', async ({ page }) => {
	await page.request.get('/api/test/login?email=mai@hotel.com');
	await page.goto('/channels');
	await page.getByRole('radio', { name: /^Google Hotels/ }).check();
	await page.getByRole('list', { name: 'Connection steps' }).getByRole('button', { name: /Step 2/ }).click();
	await expect(page.getByRole('note').filter({ hasText: 'Google shows your prices' })).toBeVisible();
	await page.keyboard.press('Escape');
	await page.getByRole('radio', { name: /^Expedia/ }).check();
	await page.getByRole('list', { name: 'Connection steps' }).getByRole('button', { name: /Step 2/ }).click();
	await expect(page.getByText('does not take direct connections from a single hotel')).toBeVisible();
});

test('the sync log and the channels page are accessible', async ({ page }) => {
	await page.request.get('/api/test/login?email=mai@hotel.com');
	for (const path of ['/channels', '/sync-log']) {
		await page.goto(path);
		await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
		const results = await new AxeBuilder({ page }).analyze();
		expect(results.violations, path).toEqual([]);
	}
});

test('picking a country brings that market\u2019s channel managers forward, and the ones that need approval show their steps', async ({ page }) => {
	await page.request.get('/api/test/login?email=mai@hotel.com');
	await page.goto('/channels');
	await expect(page.getByRole('radio', { name: /^Beds24/ })).toBeVisible();
	await page.getByLabel('Where is your hotel?').selectOption('JP');
	await expect(page.locator('summary', { hasText: 'TL-Lincoln' })).toBeVisible();
	await expect(page.locator('summary', { hasText: 'Neppan' })).toBeVisible();
	await expect(page.locator('summary', { hasText: 'STAAH' })).toBeHidden();
	await expect(page.getByRole('radio', { name: /^Channex/ })).toBeVisible();
	await page.locator('summary', { hasText: 'TL-Lincoln' }).click();
	await expect(page.getByText(/applies\. Until TL-Lincoln approves/)).toBeVisible();
	await page.getByLabel('Where is your hotel?').selectOption('VN');
	await expect(page.locator('summary', { hasText: 'STAAH' })).toBeVisible();
});

test('steps 2 to 4 open in their own panels, and close when saved', async ({ page }) => {
	await page.request.get('/api/test/login?email=mai@hotel.com');
	await page.goto('/channels');
	const steps = page.getByRole('list', { name: 'Connection steps' });
	await expect(steps.getByRole('listitem')).toHaveCount(3);
	await expect(page.getByLabel('Your hotel code on their side')).toBeHidden();

	await steps.getByRole('button', { name: /Step 2/ }).click();
	const panel = page.getByRole('dialog', { name: /Step 2/ });
	await panel.getByLabel('Your hotel code on their side').fill('PROP-1');
	await panel.getByLabel('Name of the server setting that holds the password or key').fill('CHANNEX_KEY');
	await panel.getByRole('button', { name: 'Save', exact: true }).click();
	await expect(page.getByRole('status').filter({ hasText: 'The connection is saved.' })).toBeVisible();
	await expect(panel).toBeHidden();
	await expect(steps.getByRole('listitem').nth(0).getByText('Saved, not tested')).toBeVisible();

	await steps.getByRole('button', { name: /Step 3/ }).click();
	await page.getByRole('dialog', { name: /Step 3/ }).getByRole('button', { name: 'Find matches' }).click();
	await expect(page.getByRole('alert')).toBeVisible();
});

test('each calendar link has a Copy button that confirms and puts the link on the clipboard', async ({ page, context }) => {
	await context.grantPermissions(['clipboard-read', 'clipboard-write']);
	await page.request.get('/api/test/login?email=mai@hotel.com');
	await page.goto('/channels');
	await page.getByRole('button', { name: /^(Make link|Make a new link)$/ }).first().click();
	await page.getByRole('button', { name: 'Replace link' }).click({ timeout: 1500 }).catch(() => {}); // a link that already works asks first
	await page.getByRole('button', { name: /^Copy the calendar link for / }).first().click();
	await expect(page.getByText(/Copied the calendar link for /)).toBeVisible();
	expect(await page.evaluate(() => navigator.clipboard.readText())).toMatch(/\/api\/ical\/.+\.ics$/);
});
