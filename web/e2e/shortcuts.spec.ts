import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

test('n opens New booking on Today and Calendar, ? opens the help sheet, Escape closes', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	for (const path of ['/today', '/calendar']) {
		await page.goto(path);
		await expect(page.getByRole('button', { name: 'New booking', exact: true })).toBeVisible();
		await page.keyboard.press('n');
		const dialog = page.getByRole('dialog', { name: 'New booking' });
		await expect(dialog).toBeVisible();
		await page.keyboard.press('Escape');
		await expect(dialog).toBeHidden();
	}
	await page.keyboard.press('?');
	const help = page.getByRole('dialog', { name: 'Keyboard shortcuts' });
	await expect(help).toBeVisible();
	await expect(help.locator('kbd')).toHaveCount(6); // the Calendar adds the two stay keys
	await page.keyboard.press('Escape');
	await expect(help).toBeHidden();
});

test('the Help button opens the sheet, and n is ignored while typing in search', async ({ page }) => {
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/today');
	await page.getByRole('button', { name: 'Account menu' }).click();
	await page.getByRole('menuitem', { name: 'Help and shortcuts' }).click();
	await expect(page.getByRole('dialog', { name: 'Keyboard shortcuts' })).toBeVisible();
	await page.keyboard.press('Escape');
	await page.keyboard.press('/');
	await page.keyboard.type('n');
	await expect(page.getByRole('dialog')).toHaveCount(0);
});
