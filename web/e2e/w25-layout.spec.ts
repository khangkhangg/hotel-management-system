import { expect, test, type Page } from '@playwright/test';

const out = process.env.W25_OUT;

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
	for (const caption of ['Front', 'Lobby', 'Breakfast'])
		photos.push((await (await page.request.post('/api/site/photos', { data: { kind: 'gallery', caption, data }, headers })).json()).id);
	const fields = { tagline: 'A quiet riverside hotel, ten minutes from the beach.', checkIn: 'Check-in from 2 pm.', checkOut: 'Check-out by 11 am.', children: 'Children are welcome. '.repeat(10), pets: 'No pets. '.repeat(40) };
	const text = (field: string, body: string) => page.request.put(`/api/site/texts/en/${field}`, { data: { body }, headers });
	for (const [field, body] of Object.entries(fields)) expect((await text(field, body)).status()).toBe(204);
	return async () => {
		for (const id of photos) await page.request.delete(`/api/site/photos/${id}`, { headers });
		for (const field of Object.keys(fields)) await text(field, '');
	};
}

test('theme layouts: policies inset, modern widths, retreat address, tech photos, Arabic hero', async ({ page }) => {
	test.setTimeout(300_000);
	page.setDefaultTimeout(20_000);
	const clean = await fill(page);
	const open = async (theme: string, width: number, lang = 'en') => {
		await page.setViewportSize({ width, height: 900 });
		await page.goto(`/book/main-hotel?preview=1&theme=${theme}&lang=${lang}`);
		await page.waitForLoadState('networkidle');
		await page.evaluate(() => document.fonts.ready);
		if (out) await page.screenshot({ path: `${out}/layout-${theme}-${width}-${lang}.png`, fullPage: true });
	};
	const left = (selector: string) => page.locator(selector).first().evaluate((e) => Math.round(e.getBoundingClientRect().left));
	try {
		for (const theme of ['tech', 'busy'])
			for (const width of [744, 1280]) {
				await open(theme, width);
				expect(await left('[data-part="policies"] dt'), `${theme} ${width}: policy rows line up with the title`).toBe(await left('[data-part="policies"] h2'));
				// Find us only shows when the hotel has an address.
				if (await page.locator('[data-part="visit"]').count()) expect((await left('[data-part="visit"] details > :not(summary)')) >= (await left('[data-part="visit"] h2')), `${theme} ${width}: Find us is inset like its title`).toBe(true);
			}
		await open('tech', 1280);
		const covered = await page.locator('.strip').evaluate((s) => [...s.querySelectorAll('img')].reduce((sum, i) => sum + i.getBoundingClientRect().width, 0) / s.querySelector('ul')!.clientWidth);
		expect(covered, 'tech photos fill the row').toBeGreaterThan(0.9);
		await open('modern', 1280);
		expect(await left('.pad > *'), 'modern notices line up with the rooms').toBe(await left('.rooms'));
		expect(await page.locator('.slogan').evaluate((e) => e.getBoundingClientRect().height / parseFloat(getComputedStyle(e).lineHeight)), 'modern headline lines').toBeLessThanOrEqual(4);
		await open('retreat', 744);
		if (await page.locator('.find p').count()) await expect(page.locator('.find p').first()).toHaveCSS('text-align', 'start');
		await open('elegant', 1280, 'ar');
		const middle = (selector: string) => page.locator(selector).first().evaluate((e) => {
			const r = document.createRange();
			r.selectNodeContents(e);
			const b = r.getBoundingClientRect();
			return Math.round(b.left + b.width / 2);
		});
		expect(Math.abs((await middle('.title p[dir="auto"]')) - (await middle('.title h1'))), 'Arabic hero subtitle is centred').toBeLessThanOrEqual(2);
		for (const theme of ['elegant', 'simple', 'modern', 'classic', 'busy', 'tech', 'retreat']) {
			await open(theme, 1280, 'ar');
			const off = await page.locator('[data-guest] [dir="auto"]').evaluateAll((all) =>
				all.filter((e) => getComputedStyle(e.parentElement!).textAlign === 'center' && getComputedStyle(e).textAlign !== 'center' && !getComputedStyle(e).textAlign.includes('match-parent')).map((e) => e.textContent!.slice(0, 30))
			);
			expect(off, `${theme}: hotel text stays centred in Arabic`).toEqual([]);
		}
	} finally {
		await clean();
	}
});

test('manage at 390: the hotel name is whole and the check-in day boxes show their word, with the guest name filled', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await page.route('**/api/manage/TOK', (route) =>
		route.fulfill({ json: { guest: 'Cy Dao', adults: 2, children: 0, total: 24000, due: 24000, code: 'ABCD2345', status: 'confirmed', from: '2027-01-10', to: '2027-01-12', currency: 'USD', paid: 0, cancellable: true, hotel: 'Hotel', refund: 0, penalty: 0 } })
	);
	await page.route('**/api/manage/TOK/*', (route) => route.fulfill({ json: {} }));
	await page.route('**/api/manage/TOK/meals**', (route) => route.fulfill({ json: { on: false } }));
	await page.route('**/api/public/main-hotel', async (route) => {
		const res = await route.fetch();
		await route.fulfill({ response: res, json: { ...(await res.json()), name: 'Hotel Riverside Da Nang' } });
	});
	for (const width of [320, 390]) {
		await page.setViewportSize({ width, height: 844 });
		await page.goto('/book/main-hotel/manage?token=TOK&preview=1&theme=elegant&lang=vi');
		await page.waitForLoadState('networkidle');
		const name = page.locator('header h1');
		expect(await name.evaluate((e) => e.scrollWidth - e.clientWidth), `${width}: hotel name is not cut`).toBeLessThanOrEqual(0);
		await page.getByRole('button', { name: /Làm thủ tục nhận phòng/ }).click();
		await expect(page.getByLabel('Họ và tên')).toHaveValue('Cy Dao');
		for (const word of ['Ngày', 'Tháng', 'Năm']) {
			const spare = await page.getByLabel(word, { exact: true }).first().evaluate((s: HTMLSelectElement) => {
				const c = getComputedStyle(s);
				const pen = document.createElement('canvas').getContext('2d')!;
				pen.font = c.font;
				return s.getBoundingClientRect().width - parseFloat(c.paddingLeft) - parseFloat(c.paddingRight) - pen.measureText(s.selectedOptions[0].text).width;
			});
			expect(spare, `${width}: the ${word} box shows its whole word`).toBeGreaterThanOrEqual(0);
		}
		if (out) await page.screenshot({ path: `${out}/checkin-${width}.png` });
	}
});
