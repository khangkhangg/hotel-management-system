import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

const ago = (minutes: number) => new Date(Date.now() - minutes * 60_000).toISOString();

test('an alert writes money the way every screen does', async ({ page }) => {
	await loginAs(page, 'lan@hotel.com');
	const reply = page.waitForResponse((r) => /\/api\/alerts$/.test(r.url()));
	await page.goto('/today');
	const alerts: { checkKind: string; reason: { text: string } }[] = await (await reply).json();
	const text = alerts.find((a) => a.checkKind === 'unpaid_arrival')?.reason.text ?? '';
	expect(text).toContain('₫24,000 still to pay');
	expect(text).not.toContain('USD');
});
