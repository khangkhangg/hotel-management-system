import { expect, test } from '@playwright/test';
import { api, loginAs } from './auto-helpers';

const themes = ['elegant', 'simple', 'modern', 'classic', 'busy', 'tech', 'retreat'];
const out = process.env.W24_OUT ?? '';
const day = (n: number) => new Date(Date.now() + n * 86400000).toISOString().slice(0, 10);

// Other specs change the hotel's VAT and seller, so the confirmation's VAT line is set up here.
test.beforeEach(async ({ page }) => {
	await page.request.get('/api/test/clear-limits');
	await loginAs(page, 'owner@hotel.com');
	const seller = { legalName: 'Sunrise Hotel Co., Ltd', taxCode: '0312345678', address: '12 Le Loi Street, District 1', vatPercent: 8 };
	expect((await api(page, 'PUT', '/api/invoice-settings', seller)).status).toBe(204);
	expect((await api(page, 'PUT', '/api/vat-periods', { periods: [] })).status).toBeLessThan(300);
	await page.context().clearCookies();
});

for (const theme of themes) {
	for (const width of [390, 1280]) {
		test(`${theme} ${width}: confirmation has a gap between its buttons, the nights and the VAT`, async ({ page }) => {
			await page.setViewportSize({ width, height: 900 });
			await page.route('**/api/public/main-hotel/bookings/PREVIEW', (route) =>
				route.fulfill({ json: { code: 'PREVIEW', status: 'confirmed', currency: 'USD', total: 24000, from: day(10), to: day(12), room: 'Deluxe', rooms: 1, lines: [{ description: 'Deluxe', amount: 24000 }] } }),
			);
			await page.goto(`/book/main-hotel?preview=1&theme=${theme}&done=PREVIEW`);
			await page.waitForLoadState('networkidle');
			const conf = page.locator('[data-part="confirmation"]');
			await expect(conf).toBeVisible();
			await expect(conf.getByText(/Includes VAT 8%/)).toBeVisible();
			await expect(conf.getByText(/2 nights, about/)).toBeVisible();
			const manage = await conf.getByRole('link', { name: 'Manage a booking' }).boundingBox();
			const cal = await conf.getByRole('link', { name: 'Add to calendar' }).first().boundingBox();
			if (manage && cal) {
				const gap = cal.y >= manage.y + manage.height - 1 ? cal.y - (manage.y + manage.height) : cal.x - (manage.x + manage.width);
				expect(gap, 'gap between Manage and Add to calendar').toBeGreaterThanOrEqual(6);
			}
			if (out) await page.screenshot({ path: `${out}/conf-${theme}-${width}.png`, fullPage: true });
		});
	}
}
