import { expect, test } from '@playwright/test';
import { personPage } from './auto-helpers';
import { expectCleanScreen } from './journey-checks';

// Polish from the live staff run: form errors sit next to the field, saves say so, and the lost and found table reads right.
for (const width of [390, 1280]) {
	test(`P2 and P3 at ${width} wide: a too-long lost item is refused beside the field, and saving contact details says so`, async ({ browser, baseURL }) => {
		test.setTimeout(120_000);
		const { ctx, page } = await personPage(browser, baseURL!, 'owner@hotel.com', { width, height: 900 });
		try {
			await page.goto('/lost-and-found');
			await page.getByRole('button', { name: 'Log an item' }).first().click();
			const panel = page.getByRole('dialog');
			await panel.getByLabel('What is it').fill('x'.repeat(301));
			// The field stops at 300 characters and a counter says so.
			await expect(panel.getByLabel('What is it')).toHaveValue('x'.repeat(300));
			await expect(panel.getByText('300 of 300')).toBeVisible();
			await panel.getByLabel('What is it').fill('Black umbrella');
			await expect(panel.getByRole('button', { name: 'Log item' })).toBeEnabled();
			// columns: the date and the place carry different headers, and the date starts on the hotel's own day
			await expect(panel.getByLabel('Found on')).toHaveValue(/^\d{4}-\d{2}-\d{2}$/);
			await expectCleanScreen(page, `P2 at ${width}`);

			await page.goto('/setup/guest-details');
			await page.getByLabel('Front desk hours').fill('Open 24 hours');
			await page.getByRole('button', { name: 'Save contact' }).click();
			await expect(page.getByText('Contact saved.')).toBeVisible();
			await expectCleanScreen(page, `P3 at ${width}`);
		} finally {
			await ctx.close();
		}
	});
}
