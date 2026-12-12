import { expect, test } from '@playwright/test';
import { api, personPage } from './auto-helpers.ts';
import { expectCleanScreen, outsideScreen, roomToClean } from './journey-checks.ts';

// Phone audit of the kitchen and housekeeping screens in Vietnamese: no sideways scroll, no axe findings,
// nothing outside the screen, every control at least 44 px tall.
const shotDir = process.env.SHOT_DIR;
const screens = [
	{ name: 'dishes', path: '/meals/dishes', who: 'mai@hotel.com' },
	{ name: 'plans', path: '/prices/plans', who: 'mai@hotel.com' },
	{ name: 'orders', path: '/meals/orders', who: 'mai@hotel.com' },
	{ name: 'cook', path: '/meals', who: 'mai@hotel.com' },
	{ name: 'buy', path: '/meals/buy', who: 'mai@hotel.com' },
	{ name: 'rooms', path: '/rooms', who: 'tuan@hotel.com' },
	{ name: 'shift', path: '/shift', who: 'tuan@hotel.com' },
	{ name: 'issues', path: '/issues', who: 'mai@hotel.com' },
];

// 320 px with long Vietnamese words, and Arabic right-to-left at 390.
const modes = [
	{ label: '320 vi', width: 320, locale: 'vi' },
	{ label: '390 rtl', width: 390, locale: 'en' },
];
for (const s of screens) for (const m of modes) {
	test(`${s.name} at ${m.label}`, async ({ browser, baseURL }) => {
		const mai = await personPage(browser, baseURL, 'mai@hotel.com', { width: m.width, height: 900 });
		const me = s.who === 'mai@hotel.com' ? mai : await personPage(browser, baseURL, s.who, { width: m.width, height: 900 });
		try {
			const room = await roomToClean(mai.page, `Audit ${s.name}`, 0);
			await api(mai.page, 'POST', '/api/maintenance-tickets', { roomId: room.id, description: 'Tap in the bathroom drips all night' });
			await me.page.addInitScript((l) => localStorage.setItem('staffLocale', l), m.locale);
			await me.page.goto(s.path);
			await me.page.waitForLoadState('networkidle');
			// the staff app has no Arabic yet: flipping the direction shows what the logical properties do
			if (m.label.endsWith('rtl')) await me.page.evaluate(async () => { document.documentElement.dir = 'rtl'; await Promise.all(document.getAnimations().map((a) => a.finished.catch(() => null))); }); // the segmented thumb glides to the other side
			if (shotDir) await me.page.screenshot({ path: `${shotDir}/audit-${s.name}-${process.env.SHOT_TAG ?? 'now'}-${m.label.replace(' ', '-')}.png`, fullPage: true });
			expect(await outsideScreen(me.page)).toEqual([]);
			const small = await me.page.evaluate(() =>
				[...document.querySelectorAll<HTMLElement>('a[href], button, input:not([type=hidden]), select')]
					.filter((e) => e.offsetParent && !e.closest('[aria-hidden="true"]') && e.getBoundingClientRect().height > 0 && e.getBoundingClientRect().height < 44 && !e.classList.contains('visually-hidden'))
					.map((e) => `${e.tagName} ${(e.textContent ?? '').trim().slice(0, 20)} ${Math.round(e.getBoundingClientRect().height)}`),
			);
			expect(small, 'controls under 44 px').toEqual([]);
			expect(await me.page.locator('.button.primary:visible:not(nav *, [role=navigation] *)').count(), 'filled buttons').toBeLessThanOrEqual(2);
			await expectCleanScreen(me.page, s.name);
		} finally {
			await mai.ctx.close();
			if (me !== mai) await me.ctx.close();
		}
	});
}
