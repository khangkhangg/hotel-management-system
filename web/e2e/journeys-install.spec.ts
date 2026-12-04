import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { loginAs } from './auto-helpers';

const noSideways = async (page: Page) => {
	for (const width of [320, 390, 1280]) {
		await page.setViewportSize({ width, height: 900 });
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), `sideways at ${width}`).toBe(true);
	}
};
const axe = async (page: Page) => {
	const r = await new AxeBuilder({ page }).analyze();
	expect(r.violations.map((v) => `${v.id}: ${v.nodes[0]?.html}`)).toEqual([]);
};

test('install page: signed out then signed in, right steps per device, no sideways scroll', async ({ page }) => {
	test.setTimeout(120_000);
	await page.goto('/install');
	await expect(page.getByRole('heading', { name: 'Install the app', level: 1 })).toBeVisible();
	await page.getByRole('button', { name: 'Android' }).click();
	await expect(page.getByText('Tap Install.')).toBeVisible();
	await page.getByRole('button', { name: 'iPhone or iPad' }).click();
	await expect(page.getByText(/Add to Home Screen/)).toBeVisible();
	await expect(page.getByText(/Guided Access/)).toBeVisible();
	await noSideways(page);
	await axe(page);

	await page.evaluate(() => (document.documentElement.dir = 'rtl'));
	await noSideways(page);
	await page.evaluate(() => (document.documentElement.dir = 'ltr'));

	await loginAs(page, 'owner@hotel.com');
	await page.goto('/install');
	await expect(page.getByRole('heading', { name: 'Install the app', level: 1 })).toBeVisible();
	await noSideways(page);
	await axe(page);
});
