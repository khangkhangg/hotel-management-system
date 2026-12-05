export default async (page, shot, w) => {
	await page.goto('http://127.0.0.1:5815/meals/dishes'); await page.waitForTimeout(2000);
	await shot('list', true);
	await page.getByRole('searchbox', { name: 'Search dishes' }).fill('zzz'); await shot('nomatch'); await page.getByRole('searchbox', { name: 'Search dishes' }).fill('');
	await page.getByRole('button', { name: 'Grilled sea bass' }).first().click(); await page.waitForTimeout(800); await shot('edit', true);
	await page.goBack(); await page.waitForTimeout(1200);
	await page.getByRole('link', { name: 'New dish' }).or(page.getByRole('button', { name: 'New dish' })).first().click(); await page.waitForTimeout(800); await shot('new', true);
};
