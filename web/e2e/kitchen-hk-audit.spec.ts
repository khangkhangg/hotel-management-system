import { expect, test } from '@playwright/test';
import { api, personPage } from './auto-helpers.ts';
import { expectCleanScreen, outsideScreen, roomToClean } from './journey-checks.ts';

// Phone audit of the kitchen and housekeeping screens in Vietnamese: no sideways scroll, no axe findings,
// nothing outside the screen, every control at least 44 px tall.
const shotDir = process.env.SHOT_DIR;
const screens = [
	{ name: 'orders', path: '/meals/orders', who: 'mai@hotel.com' },
	{ name: 'cook', path: '/meals', who: 'mai@hotel.com' },
	{ name: 'buy', path: '/meals/buy', who: 'mai@hotel.com' },
	{ name: 'rooms', path: '/rooms', who: 'tuan@hotel.com' },
	{ name: 'shift', path: '/shift', who: 'tuan@hotel.com' },
	{ name: 'issues', path: '/issues', who: 'mai@hotel.com' },
];

for (const s of screens) {
	test(`${s.name} at 390 in Vietnamese`, async ({ browser, baseURL }) => {
		const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width: 390, height: 900 });
		const me = s.who === 'mai@hotel.com' ? mai : await personPage(browser, baseURL, s.who, { width: 390, height: 900 });
		try {
			const room = await roomToClean(mai.page, `Audit ${s.name}`, 0);
			await api(mai.page, 'POST', '/api/maintenance-tickets', { roomId: room.id, description: 'Tap in the bathroom drips all night' });
			await me.page.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
			await me.page.goto(s.path);
			await me.page.waitForLoadState('networkidle');
			if (shotDir) await me.page.screenshot({ path: `${shotDir}/audit-${s.name}-${process.env.SHOT_TAG ?? 'now'}-390.png`, fullPage: true });
			expect(await outsideScreen(me.page)).toEqual([]);
			const small = await me.page.evaluate(() =>
				[...document.querySelectorAll<HTMLElement>('a[href], button, input:not([type=hidden]), select')]
					.filter((e) => e.offsetParent && !e.closest('[aria-hidden="true"]') && e.getBoundingClientRect().height > 0 && e.getBoundingClientRect().height < 44 && !e.classList.contains('visually-hidden'))
					.map((e) => `${e.tagName} ${(e.textContent ?? '').trim().slice(0, 20)} ${Math.round(e.getBoundingClientRect().height)}`),
			);
			expect(small, 'controls under 44 px').toEqual([]);
			await expectCleanScreen(me.page, s.name);
		} finally {
			await mai.ctx.close();
			if (me !== mai) await me.ctx.close();
		}
	});
}
