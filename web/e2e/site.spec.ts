import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { pickFile } from './auto-helpers.ts';

// A logo under 64 pixels is refused, so this one is 128 by 128.
const png = { name: 'logo.png', mimeType: 'image/png', buffer: Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAIAAAACACAIAAABMXPacAAAA+klEQVR4nO3RQQ0AIAzAwElBGpKQjIw9ekkFNLk592mxWT+IBwBAOwAA2gEA0A4AgHYAALQDAKAdAADtAABoBwBAOwAA2gEA0A4AgHYAALQDAKAdAADtAABoBwBAOwAA2gEA0A4AgHYAALQDAKAdAADtAABoBwBAOwAA2gEA0A4AgHYAALQDAKAdAADtAABoBwBAOwAA2gEA0A4AgHYAALQDAKAdAADtAABoBwBAOwAA2gEA0A4AgHYAALQDAKAdAADtAABoBwBAOwAA2gEA0A4AgHYAALQDAKAdAADtAABoBwBAOwAA2gEA0A4AgHYAALQDAKAdAAA33QdUXAP9btJMRwAAAABJRU5ErkJggg==', 'base64') };

// A page that is still fading in fails the contrast check, so the pages here do not animate.
test.use({ reducedMotion: 'reduce' });

test.describe.configure({ mode: 'serial' });

test('the owner brands the booking page and fills in its content, and a guest sees it', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.goto('/branding');
	await page.getByRole('button', { name: 'Change colour' }).click();
	await page.getByRole('button', { name: 'Ocean' }).click();
	await page.getByRole('button', { name: 'Save', exact: true }).click();
	await expect(page.getByRole('status').filter({ hasText: 'The colour is saved.' })).toBeVisible();
	await page.getByRole('button', { name: 'Change colour' }).click();
	await page.getByLabel('Colour code').fill('#FFE680');
	await expect(page.getByText('too light')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Save', exact: true })).toBeDisabled();
	await page.getByRole('button', { name: 'Ocean' }).click();
	await page.keyboard.press('Escape');
	await page.getByRole('button', { name: 'Change logo' }).click();
	await pickFile(page, 'Choose a logo', png);
	await expect(page.getByRole('status').filter({ hasText: 'The logo is saved.' })).toBeVisible();
	await expect(page.getByRole('img', { name: 'Your logo' })).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

	await page.goto('/site-content');
	await page.getByRole('button', { name: 'Edit English' }).click();
	await page.getByLabel('About the hotel').fill('A quiet hotel by the sea.');
	await page.getByRole('dialog', { name: 'Text in English' }).getByRole('button', { name: 'Save', exact: true }).click();
	await expect(page.getByRole('status').filter({ hasText: 'The English text is saved.' })).toBeVisible();
	await page.getByRole('button', { name: 'Edit amenities' }).click();
	const amenities = page.getByRole('dialog', { name: 'Amenities' });
	for (const name of ['Pool', 'Wi-Fi']) {
		// The label covers the box with a 44 px target, so a guest taps the label.
		await amenities.getByText(name, { exact: true }).click();
		await expect(amenities.getByLabel(name, { exact: true })).toBeChecked();
	}
	await amenities.getByRole('button', { name: 'Save', exact: true }).click();
	await expect(page.getByRole('status').filter({ hasText: 'The amenities are saved.' })).toBeVisible();
	await page.locator('section', { hasText: 'Photos' }).getByLabel('Caption').fill('Pool view');
	await pickFile(page, 'Add a photo', png);
	await expect(page.getByRole('status').filter({ hasText: 'The photo is added.' })).toBeVisible();
	await expect(page.getByRole('img', { name: 'Pool view' })).toBeVisible();
	// Classic shows the cover photo only, and earlier specs may have set another one, so pick this photo.
	await page.goto('/booking-site');
	await page.getByRole('button', { name: 'Choose cover photo' }).click();
	await page.getByRole('dialog', { name: 'Cover photo' }).getByRole('button', { name: 'Pool view' }).first().click();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

	await page.goto('/book/main-hotel');
	await expect(page.getByText('A quiet hotel by the sea.')).toBeVisible();
	await expect(page.getByAltText('Pool view').first()).toBeVisible();
	await expect(page.getByRole('listitem').filter({ hasText: /^Pool$/ })).toBeVisible();
	await expect(page.locator('html')).toHaveAttribute('data-brand-scope', '');
	expect(await page.evaluate(() => document.documentElement.style.getPropertyValue('--brand'))).toBe('#1D5C8F');
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});

test('the owner fills the other languages from English and each translation is marked as a draft', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.goto('/site-content');
	await page.getByRole('button', { name: 'Edit English' }).click();
	await page.getByLabel('About the hotel').fill('A quiet hotel by the sea.');
	await page.getByRole('dialog', { name: 'Text in English' }).getByRole('button', { name: 'Save', exact: true }).click();
	await expect(page.getByRole('status').filter({ hasText: 'The English text is saved.' })).toBeVisible();
	await page.getByRole('button', { name: 'Translate into the other languages' }).click();
	await expect(page.getByRole('status').filter({ hasText: 'texts translated' })).toBeVisible();
	await page.getByRole('button', { name: 'Edit Español' }).click();
	await expect(page.getByLabel('About the hotel')).toHaveValue('[es] A quiet hotel by the sea.');
	await expect(page.getByRole('note')).toContainText('A translation service wrote some of these texts');
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});
