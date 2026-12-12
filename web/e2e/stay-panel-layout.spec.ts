import { expect, test, type Page } from '@playwright/test';
import { addDays, api, hotelToday, loginAs } from './auto-helpers';
import { stayFromToday } from './journey-checks';

const SHOTS = process.env.PANEL_SHOTS;

async function lunchSet(page: Page): Promise<{ id: string }> {
	const found = (await api<{ id: string; name: string }[]>(page, 'GET', '/api/meals/packages')).body.find((p) => p.name === 'Panel lunch');
	if (found) return found;
	// earlier specs may own the dish name already, and a name can be used once
	const has = (await api<{ dishes: { id: string; name: string }[] }>(page, 'GET', '/api/meals/dishes')).body.dishes.find((d) => d.name === 'Grilled sea bass');
	const dish = has ? { body: has } : await api<{ id: string }>(page, 'POST', '/api/meals/dishes', { name: 'Grilled sea bass', allergensRecorded: true, allergens: [] });
	const made = await api<{ id: string }>(page, 'POST', '/api/meals/packages', {
		name: 'Panel lunch', category: 'lunch', priceModel: 'order', price: 1200, active: true, mealSlot: 'lunch', parts: [{ dishId: dish.body.id, quantity: 1, day: 'chosen', priceShare: 100 }]
	});
	return made.body;
}

for (const width of [744, 390]) {
	test(`stay panel with a meal at ${width}`, async ({ page }) => {
		await page.setViewportSize({ width, height: 2400 });
		await loginAs(page, 'mai@hotel.com');
		const lunch = await lunchSet(page);
		const stay = await stayFromToday(page, `Panel Meal ${width}`, 2);
		await api(page, 'POST', `/api/reservations/${stay}/meals`, { packageId: lunch.id, slot: 'lunch', dates: [addDays(await hotelToday(page), 1)], portions: 2 });
		await page.goto(`/today?reservation=${stay}`);
		await page.getByRole('dialog').waitFor();
		await page.waitForTimeout(1500);
		const panel = page.getByRole('dialog');
		const box = async (name: string | RegExp, exact = true) => (await panel.getByRole('button', { name, exact }).boundingBox())!;
		// Payment methods: every choice is its own box with a gap, and none is greyed out like a disabled button.
		const methods = await panel.getByRole('group', { name: 'Take payment at check-in' }).getByRole('button').all();
		expect(methods.length).toBe(5);
		const boxes = await Promise.all(methods.map((m) => m.boundingBox()));
		for (const [i, a] of boxes.entries())
			for (const b of boxes.slice(i + 1)) {
				const apart = a!.x + a!.width <= b!.x - 4 || b!.x + b!.width <= a!.x - 4 || a!.y + a!.height <= b!.y || b!.y + b!.height <= a!.y;
				expect(apart, 'payment choices keep a gap').toBe(true);
			}
		const contrast = await methods[1].evaluate((el) => {
			const rgb = (c: string) => c.match(/[\d.]+/g)!.slice(0, 3).map(Number);
			const lum = ([r, g, b]: number[]) => [r, g, b].map((v) => { v /= 255; return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4; }).reduce((s, v, i) => s + v * [0.2126, 0.7152, 0.0722][i], 0);
			let bg = el as HTMLElement | null, back = 'rgba(0, 0, 0, 0)';
			while (bg && /rgba\(.*, 0\)|transparent/.test(back)) { back = getComputedStyle(bg).backgroundColor; bg = bg.parentElement; }
			const [l1, l2] = [lum(rgb(getComputedStyle(el).color)), lum(rgb(back))].sort((x, y) => y - x);
			return (l1 + 0.05) / (l2 + 0.05);
		});
		expect(contrast, 'an unselected choice reads as a choice').toBeGreaterThanOrEqual(4.5);
		// Meals: the Add button sits in the Meals header, the row has a price and an action that do not overlap, one dietary line.
		const head = (await panel.getByRole('heading', { name: 'Meals', exact: true }).boundingBox())!;
		const add = await box('Add meal');
		expect(Math.abs(add.y + add.height / 2 - (head.y + head.height / 2))).toBeLessThan(20);
		await expect(panel.getByText('Grilled sea bass, 2 portions')).toBeVisible();
		const price = (await panel.getByText('₫2,400', { exact: false }).first().boundingBox())!;
		const cancel = await box('Cancel meal');
		expect(cancel.y).toBeGreaterThanOrEqual(price.y + price.height - 1);
		await expect(panel.getByText(/Guest \d: Not asked/)).toHaveCount(0);
		await expect(panel.getByRole('heading', { name: 'Extras and services' })).toHaveCount(0);
		if (SHOTS) await page.screenshot({ path: `${SHOTS}/stay-${width}.png` });
	});
}
