export default async (page, shot, w) => {
	await page.goto('http://127.0.0.1:5815/meals'); await page.waitForLoadState('networkidle'); await page.waitForTimeout(2000);
	await page.getByRole('button', { name: 'Dinner', exact: true }).click(); await shot('dinner-cook', true);
	await page.getByRole('button', { name: 'Serve', exact: true }).click(); await shot('dinner-serve', true);
	await page.getByRole('button', { name: 'Close meal' }).click(); await shot('close-panel');
	await page.keyboard.press('Escape');
	await page.getByRole('button', { name: 'Booked portions' }).click(); await shot('booked-panel');
	await page.keyboard.press('Escape');
	await page.getByRole('button', { name: 'History' }).click(); await shot('history-panel');
	await page.keyboard.press('Escape');
	const mt = page.getByRole('button', { name: 'Meal times' }); if (await mt.count()) { await mt.click(); await shot('times-panel'); }
};
