import { expect, test } from '@playwright/test';
import { api, hotelToday, personPage } from './auto-helpers';
import { countActs, expectWithin } from './budget';
import { expectCleanScreen, roomToClean } from './journey-checks';

type Person = { id: string; name: string };
type Task = { id: string; roomNumber: string; assignedTo: string | null };

// M5: Tuan is away, so the manager moves his rooms to Hoa from the Rooms screen: one tap on By person, one choice.
// Choosing in a list is not a click, so the budget of 2 is 1 counted click plus 1 choice.
test('M5: a manager moves one room, then all rooms, from an absent housekeeper to another in 2 actions, with Undo', async ({ browser, baseURL }) => {
	test.setTimeout(120_000);
	const { ctx, page } = await personPage(browser, baseURL, 'daniel@hotel.com', { width: 1280, height: 900 });
	try {
		const { number: room } = await roomToClean(page, 'Journey M5', 2);
		const people = (await api<Person[]>(page, 'GET', '/api/colleagues?q=')).body;
		const [tuan, hoa] = ['Tuan Le', 'Hoa Dang'].map((n) => people.find((p) => p.name === n)!);
		const today = await hotelToday(page);
		const task = (await api<Task[]>(page, 'GET', `/api/housekeeping/tasks?date=${today}`)).body.find((x) => x.roomNumber === room)!;
		const give = (to: Person) => api(page, 'PATCH', `/api/housekeeping/tasks/${task.id}`, { assignedTo: to.id });
		expect((await give(tuan)).status).toBe(204);

		await countActs(page);
		await page.goto('/rooms');
		await page.getByRole('button', { name: 'By person', exact: true }).click();
		const from = page.getByRole('region', { name: /^Tuan Le/ });
		const to = page.getByRole('region', { name: /^Hoa Dang/ });
		await from.getByRole('row', { name: new RegExp(room) }).getByLabel(/^Move room/).selectOption({ label: 'Hoa Dang' });
		await expect(page.getByText(`Room ${room} moved to Hoa Dang.`)).toBeVisible();
		await expect(to.getByRole('row', { name: new RegExp(room) })).toBeVisible();
		await expect(from.getByRole('row', { name: new RegExp(room) })).toHaveCount(0);
		await expectWithin(page, 1, 'M5, one room');
		await expectCleanScreen(page, 'M5');

		await page.getByRole('button', { name: 'Undo' }).click();
		await expect(from.getByRole('row', { name: new RegExp(room) })).toBeVisible();

		await from.getByLabel('Move all rooms from Tuan Le').selectOption({ label: 'Hoa Dang' });
		await expect(page.getByText('Rooms moved to Hoa Dang.')).toBeVisible();
		await expect(to.getByRole('row', { name: new RegExp(room) })).toBeVisible();
		await page.getByRole('button', { name: 'Undo' }).click();
		await expect(from.getByRole('row', { name: new RegExp(room) })).toBeVisible();

		// The room is clean again for the specs that follow.
		await api(page, 'PATCH', `/api/housekeeping/tasks/${task.id}`, { status: 'done' });
	} finally {
		await ctx.close();
	}
});
