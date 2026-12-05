import { run, done } from './lib.mjs';
const W = [390, 744, 1280];
for (const who of ['kitchen', 'daniel', 'mai', 'owner']) {
	await run(`${who}@hotel.com`, W, async (page, snap) => {
		await page.goto('/meals', { waitUntil: 'networkidle' });
		await snap('cook-default');
		await page.getByRole('button', { name: 'Previous day' }).click(); await page.waitForTimeout(800);
		await page.getByRole('button', { name: 'Dinner' }).click(); await page.waitForTimeout(800);
		await snap('cook-dinner-today');
		await page.getByRole('button', { name: 'Serve', exact: true }).click(); await page.waitForTimeout(500);
		await snap('serve-dinner-today');
	}, { screen: 'meals-today' });
}
await done();
