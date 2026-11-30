import { expect, test, type Page } from '@playwright/test';
import { api } from './auto-helpers';
import { stayFromToday } from './journey-checks';

async function loginAs(page: Page, email: string) {
	expect((await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`)).status()).toBe(204);
}

test('the owner turns forgetting off and the manager cannot forget a guest until it is on again', async ({ browser, baseURL }) => {
	const tag = Date.now().toString(36).slice(-4);
	const name = `Keep Me ${tag}`;
	const owner = await browser.newContext({ baseURL });
	const mgr = await browser.newContext({ baseURL });
	try {
		const op = await owner.newPage();
		await loginAs(op, 'owner@hotel.com');
		await stayFromToday(op, name, 1);
		await op.goto('/guests');
		await op.getByRole('button', { name: 'Guest data' }).click();
		const dialog = op.getByRole('dialog', { name: 'Guest data settings' });
		const sw = dialog.getByRole('switch', { name: 'Let the desk forget guests' });
		await expect(sw).toHaveAttribute('aria-checked', 'true');
		await sw.click();
		await expect(sw).toHaveAttribute('aria-checked', 'false');
		await expect(dialog.getByText('Forgetting is turned off. Turn it on to answer a request to be forgotten.')).toBeVisible();

		const mp = await mgr.newPage();
		await loginAs(mp, 'mai@hotel.com');
		await mp.goto('/guests');
		await mp.getByRole('searchbox', { name: 'Search by name, email or phone' }).fill(name);
		await mp.getByRole('button', { name }).click();
		const panel = mp.getByRole('dialog', { name });
		await expect(panel.getByRole('button', { name: 'Forget guest' })).toBeDisabled();
		await expect(panel.getByText('Forgetting is turned off for this hotel group. The owner can turn it on.')).toBeVisible();
		await expect(mp.getByRole('button', { name: 'Guest data' })).toHaveCount(0);

		await sw.click();
		await expect(sw).toHaveAttribute('aria-checked', 'true');
		await mp.reload();
		await mp.getByRole('searchbox', { name: 'Search by name, email or phone' }).fill(name);
		await mp.getByRole('button', { name }).click();
		await expect(mp.getByRole('dialog', { name }).getByRole('button', { name: 'Forget guest' })).toBeEnabled();
	} finally {
		await owner.close();
		await mgr.close();
	}
});
