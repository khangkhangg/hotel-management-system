import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

const password = 'twelve chars ok';
const lastCode = async (page: import('@playwright/test').Page, email: string) => (await (await page.request.get(`/api/test/last-code?email=${encodeURIComponent(email)}`)).text()).trim();

// The wave 2 sign-in, sign-up, reset and invite states from the boards that the app can reach today.
test('the password field has a Show button that reveals it and a Hide button that covers it again', async ({ page }) => {
	await page.goto('/sign-in');
	const field = page.getByLabel('Password');
	await expect(field).toHaveAttribute('type', 'password');
	await page.getByRole('button', { name: 'Show' }).click();
	await expect(field).toHaveAttribute('type', 'text');
	await page.getByRole('button', { name: 'Hide' }).click();
	await expect(field).toHaveAttribute('type', 'password');
});

test('with no connection the details stay in the form, the notice says so, and Try again sends them', async ({ page }) => {
	await page.goto('/sign-in');
	await page.getByLabel('Email').fill('daniel@hotel.com');
	await page.getByLabel('Password').fill(password);
	await page.context().setOffline(true);
	await page.getByRole('button', { name: 'Sign in' }).click();
	await expect(page.getByRole('alert')).toHaveText(/No connection. Your details are kept on this phone./);
	await expect(page.getByLabel('Email')).toHaveValue('daniel@hotel.com');
	await page.context().setOffline(false);
	await page.getByRole('button', { name: 'Try again' }).click();
	await expect(page.getByRole('heading', { name: 'Enter the code we emailed you' })).toBeVisible();
	await page.getByLabel('Code').fill(await lastCode(page, 'daniel@hotel.com'));
	await page.getByRole('button', { name: 'Continue' }).click();
	await expect(page).toHaveURL(/\/today/);
});

test('a slow-down answer says how long to wait and holds Sign in until then', async ({ page }) => {
	await page.route('**/api/sign-in', (route) => route.fulfill({ status: 429, headers: { 'Retry-After': '30' }, json: { error: { code: 'too_many_attempts', message: 'Too many sign-in attempts. Try again in 15 minutes.' } } }));
	await page.goto('/sign-in');
	await page.getByLabel('Email').fill('daniel@hotel.com');
	await page.getByLabel('Password').fill(password);
	await page.getByRole('button', { name: 'Sign in' }).click();
	await expect(page.getByRole('alert')).toHaveText('Wait 30 seconds and try again, or reset your password.');
	await expect(page.getByRole('button', { name: 'Sign in' })).toBeDisabled();
	await expect(page.getByRole('link', { name: 'Forgot your password?' })).toBeVisible();
});

test('the reset request shows the sent state, holds Send again for 60 seconds, and goes back to sign-in', async ({ page }) => {
	await page.clock.install();
	await page.goto('/reset');
	await page.getByLabel('Email').fill('lan@hotel.com');
	await page.getByRole('button', { name: 'Send the link' }).click();
	await expect(page.getByRole('heading', { name: 'Check your email or messages' })).toBeVisible();
	await expect(page.getByRole('status')).toContainText('a link is on its way. It works for 30 minutes.');
	await expect(page.getByRole('button', { name: 'Send again' })).toBeDisabled();
	await expect(page.getByText('You can send it again in 60 seconds.')).toBeVisible();
	await page.clock.fastForward(61_000);
	await expect(page.getByRole('button', { name: 'Send again' })).toBeEnabled();
	await expect(page.getByRole('link', { name: 'Back to sign in' })).toBeVisible();
});

test('a reset link that is no longer valid says so, how long links work, and offers a new one', async ({ page }) => {
	await page.goto('/reset/not-a-real-token');
	await page.getByLabel('New password').fill('a brand new passphrase');
	await page.getByRole('button', { name: 'Save password' }).click();
	await expect(page.getByRole('heading', { name: 'Choose a new password' })).toBeVisible();
	await expect(page.getByRole('alert')).toHaveText('This link is not valid any more.');
	await expect(page.getByText('Links work for 30 minutes. Ask for a new one.')).toBeVisible();
	await page.getByRole('link', { name: 'Send a new link' }).click();
	await expect(page).toHaveURL(/\/reset$/);
});

test('the expired-session note shows on sign-in, in the status area', async ({ page }) => {
	await page.goto('/sign-in?expired=1');
	await expect(page.getByRole('status')).toHaveText('You were signed out after a long time without use. What you typed is kept and opens after you sign in.');
});

const states = ['/sign-in', '/sign-in?expired=1', '/sign-up', '/reset', '/reset/not-a-real-token', '/invite/not-a-real-token'];
for (const width of [320, 390, 744, 1280]) {
	test(`every sign-in state passes axe and has no sideways scroll at ${width} px, with 44 px controls`, async ({ page }) => {
		await page.setViewportSize({ width, height: 800 });
		for (const path of states) {
			await page.goto(path);
			await expect(page.locator('main')).toBeVisible();
			const fits = await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth);
			expect(fits, `${path} scrolls sideways at ${width}`).toBe(true);
			const small = await page.locator('main :is(button, input, select, a.button)').evaluateAll((els) =>
				els.filter((el) => el.getBoundingClientRect().height > 0 && el.getBoundingClientRect().height < 44).map((el) => el.outerHTML.slice(0, 60))
			);
			if (width < 1024) expect(small, `${path} has controls under 44 px`).toEqual([]);
			const result = await new AxeBuilder({ page }).analyze();
			expect(result.violations.map((v) => `${v.id}: ${v.nodes[0]?.html}`), path).toEqual([]);
		}
	});
}
