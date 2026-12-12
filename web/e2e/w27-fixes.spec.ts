import { expect, test, type Page } from '@playwright/test';
import { addDays, addRoom, api, hotelToday } from './auto-helpers';

test.use({ reducedMotion: 'reduce' });

const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);
const shot = async (page: Page, name: string) => {
	if (process.env.W27_SHOTS) await page.screenshot({ path: `${process.env.W27_SHOTS}/${name}-${page.viewportSize()!.width}.png` });
};
async function loginAs(page: Page, email: string) {
	expect((await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`)).status()).toBe(204);
}

for (const width of [390, 744]) {
	test.describe(`at ${width} px`, () => {
		test.beforeEach(async ({ page }) => page.setViewportSize({ width, height: 1000 }));

		test('a group refuses a release date before today and names the field', async ({ page }) => {
			await loginAs(page, 'lan@hotel.com');
			await page.goto('/guests/groups');
			await page.getByRole('button', { name: 'New group' }).first().click();
			const form = page.getByRole('dialog', { name: 'New group' });
			await form.getByLabel('Group name').fill('Spec past release');
			await form.getByLabel('Arrival').fill(day(20));
			await form.getByLabel('Departure').fill(day(22));
			await form.getByLabel('Rooms in the block').fill('2');
			await form.getByLabel('Release unused rooms on').fill(day(-1));
			await form.getByRole('button', { name: 'Save group' }).click();
			await expect(form.getByText('Choose today or a later day.')).toBeVisible();
			await shot(page, 'group-past-release');
		});

		test('a group panel keeps its buttons on one row, sets Delete apart and books into the held room type', async ({ page }) => {
			await loginAs(page, 'lan@hotel.com');
			await page.goto('/guests/groups');
			await page.getByRole('button', { name: 'New group' }).first().click();
			const form = page.getByRole('dialog', { name: 'New group' });
			await form.getByLabel('Group name').fill(`Spec panel ${width}`);
			await form.getByLabel('Arrival').fill(day(width === 390 ? 40 : 50));
			await form.getByLabel('Departure').fill(day(width === 390 ? 42 : 52));
			await form.getByLabel('Rooms in the block').fill('2');
			const hold = form.getByLabel('Hold these rooms off sale');
			// Own data: the held type is the non-default one with the most rooms, so earlier specs that add or drop rooms cannot starve the hold.
			const types = (await api<{ id: string; name: string }[]>(page, 'GET', '/api/room-types')).body;
			const rooms = (await api<{ roomTypeId: string }[]>(page, 'GET', '/api/rooms')).body;
			const held = types.slice(1).sort((a, b) => rooms.filter((r) => r.roomTypeId === b.id).length - rooms.filter((r) => r.roomTypeId === a.id).length)[0];
			const typeName = held.name;
			await hold.selectOption({ label: typeName });
			await form.getByRole('button', { name: 'Save group' }).click();
			const panel = page.getByRole('dialog', { name: `Spec panel ${width}` });
			await expect(panel.getByText(/Rooms held off sale/)).toBeVisible();
			const footer = panel.locator('footer').first();
			const tops = await footer.locator('button, a').evaluateAll((els) => els.map((e) => Math.round(e.getBoundingClientRect().top)));
			expect(new Set(tops).size, `footer buttons on rows ${tops}`).toBe(1);
			const del = panel.getByRole('button', { name: 'Delete group' });
			const edit = panel.getByRole('button', { name: 'Edit group' });
			expect(await del.evaluate((e) => getComputedStyle(e).color)).not.toBe(await edit.evaluate((e) => getComputedStyle(e).color));
			expect(await footer.getByRole('button', { name: 'Delete group' }).count()).toBe(0);
			await shot(page, 'group-panel');
			await panel.getByRole('link', { name: 'Book a room for this group' }).click();
			await expect(page).toHaveURL(/roomType=/);
			const booking = page.getByRole('dialog', { name: 'New booking' });
			await expect(booking.getByText(`For group Spec panel ${width}`)).toBeVisible();
			await expect(booking.getByRole('button', { name: typeName, pressed: true })).toBeVisible();
			await shot(page, 'group-book');
			// clean up: back to the group and delete it
			await page.goto('/guests/groups');
			await page.locator('li, tr').filter({ hasText: `Spec panel ${width}` }).first().click();
			await page.getByRole('dialog', { name: `Spec panel ${width}` }).getByRole('button', { name: 'Delete group' }).click();
			await page.getByRole('dialog', { name: /^Delete / }).getByRole('button', { name: 'Delete this group' }).click();
		});

		test('Open group on the calendar opens that group', async ({ page }) => {
			await loginAs(page, 'lan@hotel.com');
			await page.goto('/guests/groups');
			await page.getByRole('button', { name: 'New group' }).first().click();
			const form = page.getByRole('dialog', { name: 'New group' });
			await form.getByLabel('Group name').fill(`Spec open ${width}`);
			// The hotel's day, not UTC's: a group that arrives today is already released, so the calendar leaves it out.
			const today = await hotelToday(page);
			await addRoom(); // one free room of the first type, whatever earlier specs booked
			await form.getByLabel('Arrival').fill(addDays(today, 1));
			await form.getByLabel('Departure').fill(addDays(today, 3));
			await form.getByLabel('Rooms in the block').fill('1');
			await form.getByLabel('Hold these rooms off sale').selectOption({ index: 1 });
			await form.getByRole('button', { name: 'Save group' }).click();
			await expect(page.getByRole('dialog', { name: `Spec open ${width}` })).toBeVisible();
			await page.goto('/calendar');
			await page.getByRole('button', { name: /^Held groups/ }).click();
			await page.locator('li, tr').filter({ hasText: `Spec open ${width}` }).getByRole('link', { name: /Open group/ }).click();
			await expect(page.getByRole('dialog', { name: `Spec open ${width}` })).toBeVisible();
			await shot(page, 'heldgroups-open');
		});

		test('the kiosk has no staff menu or search and keeps its keypad in the middle', async ({ page }) => {
			await loginAs(page, 'lan@hotel.com');
			await page.goto('/kiosk');
			await expect(page.getByRole('heading', { name: 'Desk kiosk' })).toBeVisible();
			await expect(page.getByRole('link', { name: 'Calendar' })).toHaveCount(0);
			await expect(page.getByRole('button', { name: /^Search/ })).toHaveCount(0);
			await page.getByRole('button', { name: /Lan Vo/ }).click();
			const keys = (await page.locator('.keys').boundingBox())!;
			const actions = (await page.locator('.pin .actions').boundingBox())!;
			const card = (await page.locator('.keys').evaluate((e) => e.closest('section')!.getBoundingClientRect().toJSON())) as { left: number; width: number };
			expect(Math.abs(keys.x + keys.width / 2 - (card.left + card.width / 2)), 'keypad centred in its card').toBeLessThan(3);
			expect(Math.abs(actions.x - keys.x)).toBeLessThan(2);
			expect(Math.abs(actions.width - keys.width)).toBeLessThan(2);
			await shot(page, 'kiosk-pin');
		});

		test('end of day labels the day close and the shift handover apart', async ({ page }) => {
			await loginAs(page, 'lan@hotel.com');
			await page.goto('/money/end-of-day');
			await expect(page.getByRole('heading', { name: 'Close the day' })).toBeVisible();
			await expect(page.getByLabel('Counted cash for the day')).toBeVisible();
			await expect(page.getByLabel('Cash in the tin at handover')).toBeVisible();
			await expect(page.getByText(/It does not close the day/)).toBeVisible();
			if (process.env.W27_SHOTS) await page.screenshot({ path: `${process.env.W27_SHOTS}/endofday-full-${width}.png`, fullPage: true });
		});

		test('the night panel counts rooms once and says why a price cannot be saved', async ({ page }) => {
			test.skip(width < 600, 'the night grid is a tablet and desktop view');
			await loginAs(page, 'rita@hotel.com');
			await page.goto('/prices/rates');
			await page.getByRole('button', { name: /^Deluxe, .*₫\d+/ }).nth(1).click();
			const dialog = page.getByRole('dialog');
			await expect(dialog.locator('dt:has-text("Whole hotel") + dd')).toBeVisible();
			const price = dialog.getByLabel('Price for this night');
			const save = dialog.getByRole('button', { name: /^Save/ });
			await price.fill('99999999999');
			await expect(dialog.getByText(/Enter a price of .* or less/)).toBeVisible();
			await expect(save).toBeDisabled();
			await price.fill('abc'); // letters stay in the field, with a reason
			await expect(price).toHaveValue('abc');
			await expect(dialog.getByText(/^Use digits only/)).toBeVisible();
			await expect(save).toBeDisabled();
			await price.fill('0');
			await expect(dialog.getByText('The price must be above 0.', { exact: false })).toBeVisible();
			await expect(save).toBeDisabled();
			await shot(page, 'price-panel');
		});

		test('yield rules fold the empty channel card into one line with a next step', async ({ page }) => {
			await loginAs(page, 'rita@hotel.com');
			await page.goto('/prices/yield');
			await expect(page.getByRole('heading', { name: 'Prices on the booking sites' })).toHaveCount(0);
			await expect(page.getByRole('link', { name: 'Check channel prices' })).toBeVisible();
			await shot(page, 'yield');
		});

		test('promo suggestions keep the code on one line', async ({ page }) => {
			await loginAs(page, 'mai@hotel.com');
			await page.goto('/prices/promo-codes');
			await expect(page.getByRole('heading', { name: 'Promo codes', level: 1 })).toBeVisible();
			for (const code of await page.locator('strong .code').all()) {
				const h = (await code.boundingBox())!.height;
				expect(h, 'code wraps').toBeLessThan(40);
			}
			await shot(page, 'promo');
		});

		test('rate plans say what a cancellation costs in words', async ({ page }) => {
			await loginAs(page, 'mai@hotel.com');
			await page.goto('/prices/plans');
			await expect(page.getByRole('heading', { name: 'Rate plans', level: 1 })).toBeVisible();
			await expect(page.getByText(/Late cancellation: /)).toHaveCount(0);
			await shot(page, 'plans');
		});
	});
}
