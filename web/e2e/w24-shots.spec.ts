import { test } from '@playwright/test';

// Renders for the design review: set W24_OUT to a folder to keep the pictures.
const themes = ['elegant', 'simple', 'modern', 'classic', 'busy', 'tech', 'retreat'];
const out = process.env.W24_OUT ?? '';
const day = (n: number) => new Date(Date.now() + n * 86400000).toISOString().slice(0, 10);

for (const theme of themes) {
	test(`${theme}: manage, extras, check-in and the date sheet render`, async ({ page }) => {
		test.skip(!out, 'pictures only');
		await page.setViewportSize({ width: 390, height: 900 });
		await page.route('**/api/manage/TOK', (route) =>
			route.fulfill({ json: { guest: 'Lena Fischer', adults: 2, children: 0, total: 24000, due: 24000, code: 'ABCD2345', status: 'confirmed', from: day(10), to: day(12), currency: 'USD', paid: 0, cancellable: true, refund: 0, penalty: 0, hotelRefund: 0, hotel: 'Main hotel', room: 'Deluxe', requests: '', serviceRequests: [{ id: 'r1', service: 'Sunset boat ride', date: '', time: '16:00', status: 'pending' }], arrivalTime: '', email: 'lena@example.com', source: 'website', address: '1 Sample Street', arrival: null } }),
		);
		await page.route('**/api/manage/TOK/registration', (route) => route.fulfill({ json: { status: '', people: 1, photoDays: 30 } }));
		await page.route('**/api/manage/TOK/meals**', (route) => route.fulfill({ json: { on: false } }));
		await page.route('**/api/public/main-hotel', async (route) => {
			const res = await route.fetch();
			const j = await res.json();
			j.extras = [
				{ id: 'e1', name: 'Airport transfer', unit: 'each', price: 25000 },
				{ id: 'e2', name: 'Breakfast buffet', unit: 'per_person_night', price: 9000 },
				{ id: 'e3', name: 'Late check-out until 4 pm', unit: 'each', price: 15000 },
			];
			await route.fulfill({ response: res, json: j });
		});
		await page.goto(`/book/main-hotel/manage?token=TOK&preview=1&theme=${theme}`);
		await page.waitForLoadState('networkidle');
		await page.waitForTimeout(400);
		await page.screenshot({ path: `${out}/manage-${theme}.png`, fullPage: true });
		await page.getByRole('button', { name: 'Add to your stay' }).click();
		await page.waitForTimeout(600);
		await page.screenshot({ path: `${out}/${theme}-extras.png` });
		await page.keyboard.press('Escape');
		await page.getByRole('button', { name: /Check in online/ }).click();
		await page.waitForTimeout(800);
		await page.screenshot({ path: `${out}/${theme}-checkin.png` });
		await page.getByRole('button', { name: 'Send' }).last().click().catch(() => {});
		await page.waitForTimeout(400);
		await page.screenshot({ path: `${out}/${theme}-checkin-errors.png` });
		await page.goto(`/book/main-hotel?preview=1&theme=${theme}`);
		await page.waitForLoadState('networkidle');
		// Simple has date fields on the page instead of a sheet.
		if (theme !== 'simple') {
			await page.locator('[data-part="date-open"]:visible').or(page.getByRole('button', { name: /^(Arrive|Arriving)|Change$/ })).first().click();
			await page.getByRole('dialog').waitFor();
		}
		await page.waitForTimeout(800);
		await page.screenshot({ path: `${out}/${theme}-datesheet.png` });
	});
}
