import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

// A page that is still fading in fails the contrast check, so the pages here do not animate.
test.use({ reducedMotion: 'reduce' });

// The suggestion goes in through the test route; the page and the API do everything else.
const seed = async (page: Page, title: string, effect: number, risk: 'safe' | 'check') => {
	const res = await page.request.get(`/api/test/suggestion?title=${encodeURIComponent(title)}&effect=${effect}&risk=${risk}`);
	expect(res.ok()).toBe(true);
};

test('a manager approves one change, the safe ones together, and undoes a batch', async ({ page }) => {
	await page.request.get('/api/test/login?email=daniel@hotel.com');
	const stamp = Date.now().toString(36);
	const [big, small, risky, last] = [`Raise big ${stamp}`, `Raise small ${stamp}`, `Raise risky ${stamp}`, `Raise last ${stamp}`];
	await seed(page, big, 90000, 'safe');
	await seed(page, small, 5000, 'safe');
	await seed(page, risky, 7000, 'check');
	await seed(page, last, 1000, 'safe');

	const row = (title: string) => page.getByRole('button', { name: new RegExp(`^${title}`) }); // the title that opens the reasons
	await page.goto('/prices/approvals');
	await expect(page.getByRole('heading', { name: 'Approvals', level: 1 })).toBeVisible();
	await expect(page.getByRole('navigation', { name: 'Prices' }).getByRole('button', { name: 'Approvals' })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Approve 3 safe changes' })).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

	// The reasons open in a side panel, and the panel closes with Escape.
	await row(risky).click();
	const panel = page.getByRole('dialog', { name: 'Why this suggestion' });
	await expect(panel.getByText('Occupancy')).toBeVisible();
	await expect(panel.getByText('92 percent')).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(panel).toBeHidden();

	// One approval takes the row off the list and says so.
	await page.getByRole('button', { name: new RegExp(`^Approve\\s*${big}$`) }).click();
	await expect(page.getByRole('status').filter({ hasText: `Approved: ${big}.` })).toBeVisible();
	await expect(row(big)).toHaveCount(0);

	// The batch takes only the safe ones. The risky one stays.
	await page.getByRole('button', { name: 'Approve 2 safe changes' }).click();
	await expect(page.getByRole('status').filter({ hasText: '2 approved.' })).toBeVisible();
	await expect(row(small)).toHaveCount(0);
	await expect(row(risky)).toBeVisible();
	await expect(page.getByRole('button', { name: /^Approve \d+ safe/ })).toHaveCount(0);

	// Undo puts the batch back as it was.
	await page.getByRole('button', { name: 'Undo' }).last().click();
	await expect(page.getByRole('status').filter({ hasText: 'Approval undone.' })).toBeVisible();
	await expect(row(risky)).toBeVisible();
});

test('the page says what belongs here when nothing waits', async ({ page }) => {
	await page.request.get('/api/test/login?email=daniel@hotel.com');
	await page.route('**/api/suggestions', (route) => route.fulfill({ json: [] }));
	await page.goto('/prices/approvals');
	await expect(page.getByText('Nothing to approve')).toBeVisible();
	await expect(page.getByText(/a new price, a promo code, a reply or an extra/)).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});
