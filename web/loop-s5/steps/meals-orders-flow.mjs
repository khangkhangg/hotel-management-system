export default async (page, shot, w) => {
	await page.goto('http://127.0.0.1:5815/meals/orders'); await page.waitForTimeout(2000);
	await page.getByRole('button', { name: '7 days' }).click(); await page.waitForTimeout(1200); await shot('week', true);
	await page.getByRole('combobox').first().click().catch(() => {}); await shot('filter');
	await page.keyboard.press('Escape');
	await page.getByRole('searchbox').fill('zzz'); await shot('nomatch'); await page.getByRole('searchbox').fill('');
	await page.getByRole('button', { name: '158' }).first().click(); await shot('row-panel');
};
