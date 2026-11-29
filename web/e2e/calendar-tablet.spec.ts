import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

// The test hotel starts empty, so book a room for the first two nights by dragging on the wide board.
async function bookOnBoard(page: Page, room: string) {
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/calendar');
	const row = page.getByRole('group', { name: `Room ${room}` });
	const cell = async (n: number) => {
		const box = (await row.locator('.cell').nth(n).boundingBox())!;
		return { x: box.x + box.width / 2, y: box.y + box.height / 2 };
	};
	const from = await cell(0);
	const to = await cell(1);
	await page.mouse.move(from.x, from.y);
	await page.mouse.down();
	await page.mouse.move(to.x, to.y, { steps: 6 });
	await page.mouse.up();
	const dialog = page.getByRole('dialog', { name: 'New booking' });
	await dialog.getByLabel('Guest name').fill('Tablet Guest');
	await dialog.getByRole('button', { name: 'Create booking' }).click();
	await expect(page.getByRole('dialog', { name: /Tablet Guest/ })).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(page.getByRole('dialog')).toHaveCount(0);
}

for (const width of [744, 390]) {
	test(`at ${width}px the calendar is a day list, a row opens the stay and the day can change`, async ({ page }) => {
		await loginAs(page, 'daniel@hotel.com');
		await bookOnBoard(page, width === 744 ? '108' : '107');
		await page.setViewportSize({ width, height: 900 });

		await expect(page.getByRole('region', { name: 'Day', exact: true })).toBeVisible();
		await expect(page.getByRole('region', { name: 'Calendar' })).toHaveCount(0);

		const heading = page.getByRole('region', { name: 'Day', exact: true }).getByRole('heading').first();
		const today = await heading.innerText();
		await page.getByRole('button', { name: 'Next day' }).click();
		await expect(heading).not.toHaveText(today);
		await page.getByRole('button', { name: 'Today' }).click();
		await expect(heading).toHaveText(today);

		await page.getByRole('region', { name: 'Day', exact: true }).getByRole('button', { name: /Tablet Guest/ }).first().click();
		await expect(page.getByRole('dialog', { name: /Tablet Guest/ })).toBeVisible();
		await expect(page).toHaveURL(/reservation=/);
	});
}

test('at 1280px the board is still the calendar', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 900 });
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/calendar');
	await expect(page.getByRole('region', { name: 'Calendar' })).toBeVisible();
	await expect(page.getByRole('region', { name: 'Day', exact: true })).toHaveCount(0);
});
