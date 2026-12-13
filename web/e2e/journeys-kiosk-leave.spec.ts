import { expect, test } from '@playwright/test';
import { api, loginAs, personPage } from './auto-helpers.ts';

test('the desk kiosk is left with a right PIN only, and five wrong ones lock it', async ({ browser, baseURL, page }) => {
	const boss = await personPage(browser, baseURL, 'mai@hotel.com');
	await loginAs(page, 'minh@hotel.com'); // a person no other spec gives a PIN, so the lock hurts nobody else
	const me = (await api<{ user: { id: string } }>(page, 'GET', '/api/me')).body.user.id;
	const setPin = async () => expect((await api(boss.page, 'PUT', `/api/duty/staff/${me}/pin`, { pin: '2468' })).status).toBe(204);
	await setPin();

	const dialog = page.getByRole('dialog', { name: 'Leave kiosk' });
	const open = async () => {
		await page.goto('/kiosk');
		await page.getByRole('button', { name: 'Leave kiosk' }).click();
	};
	const tryPin = async (pin: string) => {
		await dialog.getByLabel('PIN', { exact: true }).fill(pin);
		await dialog.getByRole('button', { name: 'Leave kiosk' }).click();
	};
	const refused = async (pin: string) => {
		await tryPin(pin);
		await expect(dialog.getByLabel('PIN', { exact: true })).toHaveValue(''); // cleared once the server has answered
	};

	await open();
	await refused('0000');
	await expect(dialog).toContainText('That PIN is not right.');
	await page.goto('/reports'); // still held
	await expect(page).toHaveURL(/\/kiosk$/);

	await open();
	await tryPin('2468');
	await expect(page).not.toHaveURL(/\/kiosk$/);

	await open();
	for (let i = 0; i < 5; i++) await refused('0000');
	await refused('2468');
	await expect(dialog).toContainText(/too many|locked|minutes/i);
	await expect(page).toHaveURL(/\/kiosk$/);

	await setPin(); // a new PIN clears the lock
	await boss.ctx.close();
});
