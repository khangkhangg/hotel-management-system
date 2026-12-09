import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { pickFile } from './auto-helpers.ts';

const png = 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==';

test.use({ reducedMotion: 'reduce' });
test.describe.configure({ mode: 'serial' });

test('the owner sets legal details, footer contact and the cover photo in panels, and guests see them', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.goto('/site-content');
	const lobby = `Lobby ${Date.now()}`; // a new caption each run, so photos left by earlier runs never match twice
	for (const caption of ['Pool', lobby]) {
		await page.locator('section', { hasText: 'Photos' }).getByLabel('Caption').fill(caption);
		const saved = page.waitForResponse((r) => r.url().endsWith('/api/site/photos') && r.request().method() === 'POST');
		await pickFile(page, 'Add a photo', { name: 'p.png', mimeType: 'image/png', buffer: Buffer.from(png, 'base64') });
		expect((await saved).ok()).toBe(true);
		await expect(page.getByRole('status')).toHaveText('The photo is added.');
	}
	await page.goto('/booking-site');

	await page.getByRole('button', { name: 'Edit legal details' }).click();
	const legal = page.getByRole('dialog', { name: 'Legal details' });
	await legal.getByLabel('Legal name').fill('Sea Inn Company');
	await legal.getByLabel('Tax code').fill('0312345678');
	await legal.getByLabel('Address').fill('1 Beach Road, Nha Trang');
	await legal.getByRole('button', { name: 'Save', exact: true }).click();
	await expect(page.getByText('Sea Inn Company · 0312345678')).toBeVisible();

	await page.getByRole('button', { name: 'Edit footer contact' }).click();
	const footer = page.getByRole('dialog', { name: 'Footer contact' });
	await footer.getByLabel('Phone').fill('+84 258 123 456');
	await footer.getByLabel('Email').fill('hello@seainn.test');
	await footer.getByRole('button', { name: 'Save', exact: true }).click();
	await expect(page.getByText('+84 258 123 456 · hello@seainn.test')).toBeVisible();

	await page.getByRole('button', { name: 'Choose cover photo' }).click();
	const cover = page.getByRole('dialog', { name: 'Cover photo' });
	await cover.getByRole('button', { name: lobby }).click();
	await expect(cover).toBeHidden(); // the panel's own list also says Lobby until it closes
	await expect(page.locator('section').getByText(lobby, { exact: true })).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

	const info = await (await page.request.get('/api/public/main-hotel')).json();
	expect(info.site.photos[0].caption).toBe(lobby);
	expect(info.legal.name).toBe('Sea Inn Company');
	expect(info.legal.phone).toBe('+84 258 123 456');
});
