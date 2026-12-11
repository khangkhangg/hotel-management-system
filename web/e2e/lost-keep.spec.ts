import { expect, test } from '@playwright/test';
import { api, personPage } from './auto-helpers.ts';

test.skip(process.env.HOTEL_DEMO !== '1', 'needs the demo hotel (HOTEL_DEMO=1)');

// Lost-search-none, Lost-keep-passed, Lost-police and Lost-giveback boards.
test('lost and found: keep date, search, police handover and the ID check on a valuable', async ({ browser, baseURL }) => {
	const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width: 1280, height: 900 });
	const post = (body: object) => api(mai.page, 'POST', '/api/lost-items', body);
	await post({ description: 'Black umbrella', location: 'Room 105', foundOn: '2026-11-22' });
	await post({ description: 'Gold ring', location: 'Room 207', foundOn: '2026-11-15', valuable: true });
	await post({ description: "Child's jacket", location: 'Lobby', foundOn: '2025-10-19', keepUntil: '2025-11-18' });
	await mai.page.goto('/lost-and-found');

	await expect(mai.page.getByRole('cell', { name: 'Dec 22' }).first()).toBeVisible(); // 30 days
	await expect(mai.page.getByRole('cell', { name: 'Feb 13' }).first()).toBeVisible(); // valuable, 90 days

	await mai.page.getByRole('searchbox', { name: 'Search items' }).fill('umbrellaa');
	await expect(mai.page.getByText('Nothing found')).toBeVisible();
	await expect(mai.page.getByText('No item, place or guest matches "umbrellaa"')).toBeVisible();
	await mai.page.getByRole('searchbox', { name: 'Search items' }).fill('');

	const jacketRow = mai.page.getByRole('row', { name: /Child's jacket/ });
	await expect(jacketRow.getByText('Keep date passed')).toBeVisible();
	await jacketRow.getByRole('button', { name: 'Decide' }).click();
	await mai.page.getByRole('button', { name: 'Hand to police or commune' }).click();
	const save = mai.page.getByRole('button', { name: 'Save handover' });
	await expect(save).toBeDisabled();
	await mai.page.getByLabel('Record number').fill('BB-4411');
	await save.click();
	await expect(jacketRow.getByText('Handed to police')).toBeVisible();

	const ringRow = mai.page.getByRole('row', { name: /Gold ring/ });
	await ringRow.getByRole('button', { name: 'Hand over' }).click();
	const giveBack = mai.page.getByRole('button', { name: 'Mark returned' });
	await expect(giveBack).toBeDisabled();
	await mai.page.getByLabel('Checked their ID').check({ force: true });
	await expect(giveBack).toBeEnabled();
	await mai.ctx.close();
});
