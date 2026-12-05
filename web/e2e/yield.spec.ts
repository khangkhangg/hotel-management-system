import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

// A page that is still fading in fails the contrast check, so the pages here do not animate.
test.use({ reducedMotion: 'reduce' });

test('a manager adds a yield rule, sees what it would have done, changes it and removes it', async ({ page }) => {
	await page.request.get('/api/test/login?email=mai@hotel.com');
	await page.goto('/prices/yield');
	await expect(page.getByRole('heading', { name: 'No rules yet' })).toBeVisible();

	await page.getByRole('button', { name: 'New rule' }).first().click();
	await page.getByLabel('Close when fewer than this many rooms are left').fill('2');
	await expect(page.getByText(/nothing to compare yet/)).toBeVisible(); // the replay of the last 90 days, before saving
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	await page.getByRole('button', { name: 'Add rule' }).click();

	await expect(page.getByText('The rule is added.')).toBeVisible();
	await expect(page.getByRole('cell', { name: /Close sales when fewer than 2 rooms are left/ }).first()).toBeVisible();
	await expect(page.getByRole('cell', { name: 'On', exact: true })).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

	for (const width of [744, 375]) {
		await page.setViewportSize({ width, height: 900 });
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
	}
	await page.setViewportSize({ width: 1280, height: 900 });

	await page.getByRole('button', { name: /^Review/ }).first().click();
	await page.getByLabel('Close when fewer than this many rooms are left').fill('1');
	await page.getByRole('button', { name: 'Save rule' }).click();
	await expect(page.getByText('The rule is changed.')).toBeVisible();
	await expect(page.getByRole('cell', { name: /Close sales when fewer than 1 room is left/ }).first()).toBeVisible();
	await page.getByRole('button', { name: 'Undo' }).last().click();
	await expect(page.getByRole('cell', { name: /fewer than 2 rooms/ }).first()).toBeVisible();

	await page.getByRole('button', { name: /^Review/ }).first().click();
	await page.getByRole('button', { name: 'Remove', exact: true }).click();
	await page.getByRole('button', { name: 'Remove rule' }).click();
	await expect(page.getByRole('heading', { name: 'No rules yet' })).toBeVisible();
});
