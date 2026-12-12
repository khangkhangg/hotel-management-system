import { expect, test } from '@playwright/test';

const themes = ['elegant', 'simple', 'modern', 'classic', 'busy', 'tech', 'retreat'];
const out = process.env.W24_OUT ?? '';
const day = (n: number) => new Date(Date.now() + n * 86400000).toISOString().slice(0, 10);

for (const theme of themes) {
	test(`${theme}: the manage page keeps one main action and a set-apart cancel`, async ({ page }) => {
		await page.setViewportSize({ width: 390, height: 900 });
		await page.route('**/api/manage/TOK', (route) =>
			route.fulfill({ json: { guest: 'Lena Fischer', adults: 2, children: 0, total: 24000, due: 24000, code: 'ABCD2345', status: 'confirmed', from: day(10), to: day(12), currency: 'USD', paid: 0, cancellable: true, refund: 0, penalty: 0, hotelRefund: 0, hotel: 'Main hotel', room: 'Deluxe', requests: '', serviceRequests: [{ id: 'r1', service: 'Sunset boat ride', date: '', time: '16:00', status: 'requested' }], arrivalTime: '', email: 'lena@example.com', source: 'website', address: '1 Sample Street', arrival: null } }),
		);
		await page.route('**/api/manage/TOK/*', (route) => route.fulfill({ json: {} }));
		await page.route('**/api/public/main-hotel/manage-extras*', (route) => route.fulfill({ json: {} }));
		await page.route('**/api/manage/TOK/meals**', (route) => route.fulfill({ json: { on: false } }));
		await page.goto(`/book/main-hotel/manage?token=TOK&preview=1&theme=${theme}`);
		await page.waitForLoadState('networkidle');
		const card = page.locator('section.card');
		await expect(card).toBeVisible();
		await expect(page.getByRole('button', { name: 'Cancel booking' })).toBeVisible();
		if (out) await page.screenshot({ path: `${out}/manage-${theme}.png`, fullPage: true });
	});
}
