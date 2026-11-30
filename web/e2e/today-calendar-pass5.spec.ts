import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers';

// Wave 2 Task 3, the rows that were open: confidence, panels, clock fixes, groups, popovers, offline.

const date = () => new Date(Date.now() + 864e5).toLocaleDateString('en-CA');

test('revenue: each price change shows how much evidence is behind it', async ({ page }) => {
	await loginAs(page, 'rita@hotel.com');
	const s = (confidence: string, ratePlanId: string) => ({
		date: date(), ratePlanId, ratePlanName: 'Flexible', roomType: 'Deluxe', current: 100000, price: 105000, occupancy: 0.9,
		competitor: null, reasons: ['Occupancy is 90 percent, so the price goes up 5 percent.'], held: '', sold: 9, floor: null, ceiling: null, confidence,
	});
	await page.route('**/api/price-suggestions**', (route) => route.fulfill({ json: [s('high', 'p1'), s('low', 'p2')] }));
	await page.goto('/today');
	const rows = page.getByRole('row');
	await expect(rows.filter({ hasText: 'Deluxe' }).first().getByText('High', { exact: true })).toBeVisible();
	await expect(rows.filter({ hasText: 'Deluxe' }).nth(1).getByText('Low', { exact: true })).toBeVisible();
	await expect(page.getByRole('columnheader', { name: 'Confidence' })).toBeVisible();
});
