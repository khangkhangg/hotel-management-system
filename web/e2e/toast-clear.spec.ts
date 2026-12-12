import { expect, test } from '@playwright/test';
import { loginAs } from './auto-helpers';

// A message with nothing to press must let clicks through to the page under it.
test('a plain toast never covers a row action', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/staff');
	await page.getByRole('button', { name: 'Invite user' }).click();
	await page.getByLabel('Email').fill('under-toast@hotel.com');
	await page.getByRole('button', { name: 'Send invite' }).click();
	const row = page.getByRole('row', { name: /under-toast@hotel.com/ });
	await expect(row).toContainText('Invited');
	await expect(page.locator('.toast').first()).toBeVisible();
	const actions = row.getByRole('button', { name: 'Actions' });
	await actions.scrollIntoViewIfNeeded();
	const hit = await actions.evaluate((el) => {
		const r = el.getBoundingClientRect();
		const top = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2);
		return el.contains(top) ? '' : `${top?.tagName}.${top?.getAttribute('class')} in ${top?.closest('[class]')?.className}`;
	});
	expect(hit).toBe('');
});

test('a toast with Undo still takes clicks', async ({ page }) => {
	await loginAs(page, 'owner@hotel.com');
	await page.goto('/staff');
	await page.evaluate(async () => {
		const m = await import('/src/lib/ui/toast.svelte.ts');
		m.toasts.show('Moved.', { undo: { label: 'Undo', run: () => ((window as any).undone = true) } });
	});
	await page.getByRole('button', { name: 'Undo' }).click();
	expect(await page.evaluate(() => (window as any).undone)).toBe(true);
});
