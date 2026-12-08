import { expect, test } from '@playwright/test';

// Needs the demo hotel: run with E2E_DEMO=1. On a phone, a click on More must open a list of the other screens.
test.skip(process.env.E2E_DEMO !== '1', 'needs the demo hotel (E2E_DEMO=1)');

for (const width of [320, 390, 600]) for (const [role, link] of [['Housekeeping', /Lost and found|My shift/], ['Kitchen', /My shift/], ['Revenue', /My shift|Reports/]] as const) {
	test(`${role} reaches the other screens with More at ${width} wide`, async ({ page }) => {
		await page.setViewportSize({ width, height: 844 });
		await page.goto('/sign-in');
		await page.getByRole('button', { name: 'Try the demo' }).click();
		await page.getByRole('button', { name: `Try as ${role}` }).click();
		const more = page.locator('nav.bottom button[aria-expanded]');
		await more.click();
		const sheet = page.getByRole('dialog');
		await expect(sheet).toBeVisible();
		await expect(sheet.getByRole('link', { name: link }).first()).toBeVisible();
		await sheet.getByRole('link').first().click();
		await expect(sheet).toBeHidden();
	});
}
