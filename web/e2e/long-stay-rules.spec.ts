import { expect, test } from '@playwright/test';

test.use({ viewport: { width: 390, height: 844 } });

test('the owner changes grace days and turns a tax rule on at 390 width', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.goto('/setup/long-stay');

	await page.getByRole('button', { name: 'Edit Late and people' }).click();
	const panel = page.getByRole('dialog', { name: 'Late and people' });
	await panel.getByLabel('Grace days').fill('9');
	await panel.getByRole('button', { name: 'Save late rules' }).click();
	const row = page.getByRole('row').filter({ hasText: 'Grace days' });
	await expect(row).toContainText('9 days');
	await expect(row).toContainText('Changed');

	const uk = page.getByRole('switch', { name: 'VAT, United Kingdom' });
	await uk.click();
	await page.getByRole('dialog', { name: 'Turn on VAT?' }).getByRole('button', { name: 'Turn on' }).click();
	await expect(uk).toBeChecked();
	expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
});
