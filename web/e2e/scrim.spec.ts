import { expect, test } from '@playwright/test';

// A grey cast stayed over whole screens on a phone or tablet: the open menu kept its scrim after a link was followed.
for (const width of [390, 744]) {
	test(`no scrim stays after the route changes under an open menu at ${width}`, async ({ page }) => {
		await page.request.get('/api/test/login?email=lan@hotel.com');
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/rooms');
		await page.goto('/today');
		if (width === 390) await page.locator('nav.bottom ul > li:last-child button').click();
		else await page.locator('aside.sidebar .head button').last().click();
		await expect(page.locator('.backdrop')).toHaveCount(1);
		await page.goBack(); // a route change the menu did not cause
		await expect(page.locator('.backdrop')).toHaveCount(0);
		await expect(page.locator('dialog[open]')).toHaveCount(0);
	});
}

test('a dialog open in the layout is closed when the route changes', async ({ page }) => {
	await page.request.get('/api/test/login?email=lan@hotel.com');
	await page.setViewportSize({ width: 390, height: 900 });
	await page.goto('/rooms');
	await page.goto('/today');
	await page.locator('body').click({ position: { x: 5, y: 300 } });
	await page.keyboard.press('Shift+Slash');
	await expect(page.locator('dialog[open]')).toHaveCount(1);
	await page.goBack();
	await expect(page.locator('dialog[open]')).toHaveCount(0);
});
