import { expect, test, type Page } from '@playwright/test';
import { api } from './auto-helpers';
import { stayFromToday } from './journey-checks';

async function loginAs(page: Page, email: string) {
	expect((await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`)).status()).toBe(204);
}

async function openGuest(page: Page, name: string) {
	await page.goto('/guests');
	await page.getByRole('searchbox', { name: 'Search by name, email or phone' }).fill(name);
	await page.getByRole('button', { name }).click();
	return page.getByRole('dialog', { name });
}

test('a guest who has stayed before shows a returning line, a guest with a stay to come does not', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	const tag = Date.now().toString(36).slice(-4);
	const back = `Returning ${tag}`;
	const id = await stayFromToday(page, back, 1, { roomIndex: 8, paid: true, checkIn: true });
	expect((await api(page, 'POST', `/api/reservations/${id}/check-out`)).status).toBe(204);
	const fresh = `Newcomer ${tag}`;
	await stayFromToday(page, fresh, 1);

	const panel = await openGuest(page, back);
	await expect(panel.getByText(/^Stayed here once before\. Last left on /)).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(await openGuest(page, fresh).then((p) => p.getByText(/Stayed here/))).toHaveCount(0);
});
