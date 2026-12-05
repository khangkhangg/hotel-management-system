import { expect, test } from '@playwright/test';
import { personPage } from './auto-helpers';
import { countActs, expectWithin } from './budget';
import { expectCleanScreen } from './journey-checks';

// M7: on Monday the manager opens Money, then Reports, and reads the week against the last week.
for (const who of [
	{ email: 'mai@hotel.com', width: 1280 },
	{ email: 'owner@hotel.com', width: 1280 }
]) {
	test(`M7: ${who.email.split('@')[0]} reads occupancy, ADR and RevPAR against last week in 2 clicks, and exports them`, async ({ browser, baseURL }) => {
		const { ctx, page } = await personPage(browser, baseURL, who.email, { width: who.width, height: 900 });
		try {
			await countActs(page);
			await page.goto('/today');
			await page.getByRole('link', { name: 'Money', exact: true }).click();
			await page.getByRole('tab', { name: 'Reports', exact: true }).click();

			const week = page.getByRole('region', { name: 'Weekly numbers' });
			for (const name of ['Occupancy', 'ADR', 'RevPAR', 'Pickup']) {
				await expect(week.getByText(name, { exact: true }).first()).toBeVisible();
			}
			// Every figure says what it is compared with.
			await expect(week.getByText(/Last week/)).toHaveCount(4);
			// quiet runs of empty nights fold into one row, so there are at most 14 night rows plus the header
			await expect.poll(async () => page.getByRole('table', { name: 'Next 14 nights' }).getByRole('row').count()).toBeLessThanOrEqual(15);
			await expect(page.getByRole('table', { name: 'Next 14 nights' }).getByRole('row')).not.toHaveCount(1);
			await expectWithin(page, 2, 'M7');

			const [file] = await Promise.all([page.waitForEvent('download'), week.getByRole('button', { name: 'Download weekly CSV' }).click()]);
			expect(file.suggestedFilename()).toMatch(/^weekly-numbers-\d{4}-\d{2}-\d{2}\.csv$/);
			await expectCleanScreen(page, 'M7');
		} finally {
			await ctx.close();
		}
	});
}
