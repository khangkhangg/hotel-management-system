import { expect, test, type Page } from '@playwright/test';

test.skip(process.env.HOTEL_DEMO !== '1', 'needs the demo hotel (HOTEL_DEMO=1), which has requests, rooms and a team');
test.use({ viewport: { width: 390, height: 844 }, hasTouch: true });

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

// Everything a finger can press in the main area, and the rows that open a guest or a stay.
async function small(page: Page) {
	return page.evaluate(() => {
		const sel = 'main button, main a.button, main [role="button"], main tbody tr a, main .cards .card a, main li a';
		return [...document.querySelectorAll<HTMLElement>(sel)]
			.filter((b) => b.offsetParent && !b.closest('[hidden]'))
			.map((b) => ({ name: (b.getAttribute('aria-label') ?? b.textContent ?? '').trim().slice(0, 30), h: Math.round(b.getBoundingClientRect().height * 10) / 10, w: b.getBoundingClientRect().width }))
			.filter((b) => b.h > 0 && b.h < 43.5);
	});
}

for (const email of ['mai@hotel.com', 'daniel@hotel.com'])
	for (const path of ['/', '/inbox', '/rooms', '/team']) {
		test(`touch targets for ${email} on ${path} are 44 px high at 390 px`, async ({ page }) => {
			await loginAs(page, email);
			await page.goto(path);
			await expect(page.getByRole('main')).toBeVisible();
			await page.waitForLoadState('networkidle');
			expect(await small(page)).toEqual([]);
		});
	}

test('the desk Today buttons and guest rows are 44 px with touch at desk width', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 800 });
	await loginAs(page, 'daniel@hotel.com');
	await page.goto('/');
	await page.waitForLoadState('networkidle');
	await expect(page.getByRole('button', { name: 'Assign room' }).first()).toBeVisible();
	expect(await small(page)).toEqual([]);
});

test.describe('without touch', () => {
	test.use({ hasTouch: false, viewport: { width: 1280, height: 800 } });
	test('compact desk controls stay 36 px', async ({ page }) => {
		await loginAs(page, 'daniel@hotel.com');
		await page.goto('/');
		const box = await page.getByRole('button', { name: 'Assign room' }).first().boundingBox();
		expect(box!.height).toBe(36);
	});
});
