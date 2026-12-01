import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

async function open(page: Page, width: number) {
	await page.request.get('/api/test/clear-limits');
	await page.request.get('/api/test/login?email=owner@hotel.com');
	await page.setViewportSize({ width, height: 900 });
	await page.goto('/setup/branding');
	await expect(page.getByRole('radio', { name: /Classic/ })).toBeVisible();
}
const loaded = async (page: Page) => expect(page.getByText('Loading preview')).toHaveCount(0);
// The framed guest page has its own checks, and axe counts its header against the staff one.
const violations = async (page: Page) => (await new AxeBuilder({ page }).exclude('iframe').analyze()).violations.map((v) => `${v.id} ${v.nodes[0]?.target}`);

for (const width of [390, 1280]) {
	test(`the theme picker passes axe at ${width}px`, async ({ page }) => {
		await open(page, width);
		if (width < 640) await page.getByRole('button', { name: 'Preview', exact: true }).click();
		await loaded(page);
		await expect(page.getByText('The preview did not load')).toHaveCount(0);
		await expect(page.frameLocator('iframe[title="Preview of Classic"]').locator('html')).toHaveAttribute('data-theme', 'classic');
		expect(await violations(page)).toEqual([]);
		if (width < 640) {
			await page.getByRole('button', { name: 'Back' }).click();
			expect(await violations(page)).toEqual([]);
		}
		expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)).toBeLessThanOrEqual(0);
	});
}

test('the owner switches theme, a guest sees it, and the owner restores classic', async ({ page }) => {
	await open(page, 1280);
	const values = await page.getByRole('radio').evaluateAll((all) => all.map((r) => (r as HTMLInputElement).value));
	const other = values.find((v) => v !== 'classic');
	test.skip(!other, 'only classic is built so far');
	const name = other![0].toUpperCase() + other!.slice(1);

	await page.getByRole('radio', { name: new RegExp(`^${name}`) }).check();
	await expect(page.frameLocator(`iframe[title="Preview of ${name}"]`).locator('html')).toHaveAttribute('data-theme', other!);
	await page.getByRole('button', { name: 'Use this theme' }).click();
	await expect(page.getByText(`Theme changed to ${name}`)).toBeVisible();

	await page.goto('/book/main-hotel');
	await expect(page.locator('html')).toHaveAttribute('data-theme', other!);

	await page.goto('/setup/booking-site');
	await expect(page.getByText(`Theme: ${name}`)).toBeVisible();
	await page.getByRole('link', { name: 'Change', exact: true }).click();
	await page.getByRole('radio', { name: /^Classic/ }).check();
	await page.getByRole('button', { name: 'Use this theme' }).click();
	await expect(page.getByText('Theme changed to Classic')).toBeVisible();
});
