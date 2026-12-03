import { expect, test } from '@playwright/test';

// A new hotel's owner lands in the wizard, goes through the steps, and ends on the Setup checklist.
test('a new owner is sent to the wizard, saves a step, skips one, and finishes on the checklist', async ({ page }) => {
	await page.request.get('/api/test/login?email=owner@hotel.com');
	const props = await (await page.request.get('/api/properties')).json();
	await page.context().addCookies([{ name: 'csrf', value: 't', url: test.info().project.use.baseURL! }]);
	const made = await page.request.put('/api/onboarding', { headers: { 'X-Property-Id': props[0].id, 'X-CSRF-Token': 't' }, data: { step: 'basics', skipped: [], done: false } });
	expect(made.status()).toBe(204);

	await page.goto('/');
	await expect(page).toHaveURL(/\/welcome$/);
	await expect(page.getByText('Step 1 of 8')).toBeVisible();

	await page.getByRole('button', { name: 'Skip for now' }).click(); // basics skipped
	await expect(page.getByText('Step 2 of 8')).toBeVisible();

	await page.reload(); // progress is on the server, so the wizard resumes here
	await expect(page.getByText('Step 2 of 8')).toBeVisible();

	await page.goto('/welcome?step=contact');
	await page.getByLabel('Address').fill('1 Beach Rd');
	await page.getByRole('button', { name: 'Save and continue' }).click();
	await expect(page.getByText('Step 6 of 8')).toBeVisible();

	await page.goto('/welcome?step=golive');
	await expect(page.getByText('Your hotel', { exact: true })).toBeVisible(); // the skipped step is listed
	await page.getByRole('button', { name: 'Open my checklist' }).click();
	await expect(page).toHaveURL(/\/setup$/);

	await page.goto('/'); // finished: no more redirect
	await expect(page).not.toHaveURL(/\/welcome/);
});
