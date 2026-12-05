export default async (page, shot, w) => {
	await page.goto('http://127.0.0.1:5815/extras'); await page.waitForLoadState('networkidle'); await page.waitForTimeout(2000);
	await page.getByRole('button', { name: 'Actions' }).first().click(); await shot('menu');
	await page.keyboard.press('Escape'); await shot('menu-closed');
	await page.getByRole('button', { name: 'Add extra' }).first().click(); await shot('add-panel');
	await page.getByLabel('Name', { exact: true }).fill('Airport pickup'); await page.getByLabel('Price', { exact: true }).fill('450000'); await page.getByLabel('Cost to you').fill('200000'); await shot('add-filled');
	await page.keyboard.press('Escape'); await shot('after-esc');
	await page.getByRole('button', { name: 'New package' }).click(); await shot('pkg-panel', true);
	await page.keyboard.press('Escape');
	await page.getByRole('button', { name: 'Room offers' }).click(); await shot('offers', true);
	await page.getByRole('button', { name: 'Seller packages' }).click(); await shot('sellers', true);
};
