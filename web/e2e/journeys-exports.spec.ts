import { readFile } from 'node:fs/promises';
import { expect, test, type Page } from '@playwright/test';
import { addDays, api, book, hotelToday, loginAs } from './auto-helpers.ts';

async function downloaded(page: Page, button: string) {
	const [file] = await Promise.all([page.waitForEvent('download'), page.getByRole('button', { name: button, exact: true }).click()]);
	expect(file.suggestedFilename()).toMatch(/\.csv$/);
	return (await readFile((await file.path()) as string, 'utf8')).trim().split('\n');
}

test.beforeEach(({ page }) => loginAs(page, 'owner@hotel.com'));

test('reservations and weekly files carry the same amounts as the app', async ({ page }) => {
	const today = await hotelToday(page);
	const id = await book(page, 'Export Check', today, addDays(today, 2));
	const stay = (await api<{ code: string; total: number }>(page, 'GET', `/api/reservations/${id}`)).body;
	expect(stay.total).toBeGreaterThan(0);

	await page.goto('/money/reports');
	const lines = await downloaded(page, 'Download CSV');
	expect(lines[0]).toBe('code,status,guest,arrival,departure,rooms,total,paid,currency');
	expect(lines.find((l) => l.startsWith(`${stay.code},`))).toContain(`,Export Check,${today},${addDays(today, 2)},1,${stay.total},0,VND`);

	const week = (await api<{ thisWeek: { adr: number; revpar: number } }>(page, 'GET', '/api/reports/weekly')).body.thisWeek;
	const weekly = await downloaded(page, 'Download weekly CSV');
	expect(weekly[0]).toBe('measure,this week,last week');
	expect(weekly.find((l) => l.startsWith('adr,'))?.split(',')[1]).toBe(String(week.adr));
	expect(weekly.find((l) => l.startsWith('revpar,'))?.split(',')[1]).toBe(String(week.revpar));
});

test('the registrations file has the police columns', async ({ page }) => {
	await page.goto('/guests');
	const lines = await downloaded(page, 'Export registrations');
	expect(lines[0]).toBe('full name,date of birth,sex,nationality,document type,document number,document expiry,visa type,visa expiry,entry date,port of entry,purpose of stay,room,arrival date,departure date');
});

test('the profit file has the revenue shown by the report', async ({ page }) => {
	// the Export button needs saved costs; faked here because profit.spec expects none in the database
	await page.route('**/api/profit/setup', async (route) => {
		const res = await route.fetch();
		await route.fulfill({ response: res, json: { ...(await res.json()), fixedCosts: [{ name: 'Rent', monthly: 1 }] } });
	});
	const report = page.waitForResponse('**/api/profit/report?*');
	await page.goto('/money/profit');
	const { revenue } = (await (await report).json()).current;
	const lines = await downloaded(page, 'Export');
	expect(lines[0]).toBe('"line","amount","share"');
	expect(lines).toHaveLength(11);
	expect(lines[1].split('","')[1]).toBe(String(revenue));
});

test('the meals and spending files have their columns', async ({ page }) => {
	await page.goto('/money/reports');
	await page.getByRole('button', { name: 'Food', exact: true }).click();
	await page.getByRole('button', { name: 'Meals', exact: true }).click();
	expect((await downloaded(page, 'Export CSV'))[0]).toBe('record,date,meal,dish,closed_as,closed_by,booked,served,walk_ins,left_over');
	await page.getByRole('button', { name: 'Spending', exact: true }).click();
	expect((await downloaded(page, 'Export CSV'))[0]).toBe('record,date,what,by,amount,cost,margin_estimate,status,approver,decided_by,reason,currency');
});
