import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

// A hotel with photos and long texts: the page is much longer than a new hotel's, and a book control must still be in reach.
async function fill(page: Page) {
	expect((await page.request.get('/api/test/login?email=owner@hotel.com')).status()).toBe(204);
	const property = (await (await page.request.get('/api/properties')).json())[0].id as string;
	const csrf = (await (await page.request.get('/api/csrf')).json()).token as string;
	const headers = { 'X-CSRF-Token': csrf, 'X-Property-Id': property };
	const photos: string[] = [];
	await page.goto('/sign-in');
	const data = await page.evaluate(() => {
		const c = document.createElement('canvas');
		c.width = 1200;
		c.height = 800;
		c.getContext('2d')!.fillRect(0, 0, 1200, 800);
		return c.toDataURL('image/png').split(',')[1];
	});
	for (const caption of ['Pool', 'Garden', 'Lobby', 'Breakfast']) {
		const r = await page.request.post('/api/site/photos', { data: { kind: 'gallery', caption, data }, headers });
		photos.push((await r.json()).id);
	}
	const text = (field: string, body: string) => page.request.put(`/api/site/texts/en/${field}`, { data: { body }, headers });
	await text('tagline', 'A quiet house by the river, ten minutes from the old town');
	await text('description', 'Rooms open onto the garden. '.repeat(30));
	return async () => {
		for (const id of photos) await page.request.delete(`/api/site/photos/${id}`, { headers });
		await text('tagline', '');
		await text('description', '');
	};
}

for (const name of ['classic', 'busy', 'simple', 'retreat'])
	test(`a long ${name} page keeps a book control in reach and passes axe`, async ({ page }) => {
		const clean = await fill(page);
		try {
			await page.emulateMedia({ reducedMotion: 'reduce' });
			for (const width of [320, 390]) {
				await page.setViewportSize({ width, height: 844 });
				await page.goto(`/book/main-hotel?preview=1&theme=${name}&lang=en`);
				await page.waitForLoadState('networkidle');
				await expect(page.locator('[data-part="rate"], [data-part="rates-fold"] > summary').first()).toBeAttached();
				expect((await new AxeBuilder({ page }).analyze()).violations.map((v) => `${v.id} ${v.nodes[0]?.target}`), `${name} ${width}: axe`).toEqual([]);
				const gaps: number[] = [];
				const height = await page.evaluate(() => document.documentElement.scrollHeight);
				for (let y = 0; y < height; y += 300) {
					await page.evaluate((to) => window.scrollTo(0, to), y);
					await page.waitForTimeout(150);
					const seen = await page.evaluate(() => [...document.querySelectorAll('button, a[href], summary')].some((el) => /Select room|Change|Show rooms|See rooms|Reserve, from|Rates from/.test(el.textContent ?? '') && el.getBoundingClientRect().bottom > 0 && el.getBoundingClientRect().top < innerHeight && el.checkVisibility({ visibilityProperty: true })));
					// Classic opens with the hotel's own words, so a long text pushes its date card under the first screen.
					if (!seen && !(name === 'classic' && y === 0)) gaps.push(y);
				}
				expect(gaps, `${name} ${width}: scroll positions with no book control`).toEqual([]);
			}
		} finally {
			await clean();
		}
	});
