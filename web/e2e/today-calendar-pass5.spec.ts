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

test('manager: a shift the system closed is a clock fix, one tap uses the last task and nothing moves alone', async ({ page }) => {
	await loginAs(page, 'mai@hotel.com');
	const fix = { shiftId: 's1', name: 'Tuan Nguyen', startedAt: '2026-11-23T05:00:00Z', endedAt: '2026-11-23T13:00:00Z', suggestedEnd: '2026-11-23T11:40:00Z' };
	let list = [fix];
	await page.route('**/api/duty/fixes', (route) => route.fulfill({ json: list }));
	let posted = '';
	await page.route('**/api/duty/shifts/s1/correct', (route) => { posted = route.request().postData() ?? ''; list = []; return route.fulfill({ json: { ok: true } }); });
	await page.goto('/today');
	const block = page.getByRole('region', { name: 'Clock fixes (1)' });
	await expect(block.getByText('Tuan Nguyen did not clock out')).toBeVisible();
	expect(posted).toBe('');
	await block.getByRole('button', { name: /^Use / }).click();
	await expect(page.getByRole('region', { name: /Clock fixes/ })).toHaveCount(0);
	expect(JSON.parse(posted).endedAt).toBe('2026-11-23T11:40:00.000Z');
});
