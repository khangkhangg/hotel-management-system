import { expect, test } from '@playwright/test';
import { viPage, viProblems } from './vi-helpers';

// Every sidebar, More-menu and tab screen a role may open (nav.ts), read in Vietnamese at 4 widths.
const roles: [string, string, string[]][] = [
	['front desk', 'daniel@hotel.com', ['/today', '/calendar', '/inbox', '/inbox/messages', '/inbox/services', '/guests', '/rooms', '/issues', '/extras', '/lost-and-found', '/shift',
		'/money', '/money/payments', '/money/statements', '/money/end-of-day', '/money/invoices', '/meals', '/meals/orders', '/meals/dishes', '/team']],
	['housekeeping', 'tuan@hotel.com', ['/today', '/rooms', '/issues', '/lost-and-found', '/shift']],
	['kitchen', 'kitchen@hotel.com', ['/meals', '/meals/dishes', '/meals/buy', '/shift']],
	['revenue', 'rita@hotel.com', ['/today', '/prices', '/prices/rates', '/prices/plans', '/prices/suggestions', '/prices/yield', '/prices/sales', '/prices/sources',
		'/prices/promo-codes', '/channels', '/money/reports', '/shift']]
];

for (const [who, email, paths] of roles) {
	test(`${who} opens every screen in Vietnamese at 320, 390, 744 and 1280 px`, async ({ browser, baseURL }) => {
		test.setTimeout(600_000);
		const p = await viPage(browser, baseURL, email);
		try {
			const found: string[] = [];
			for (const path of paths) for (const width of [1280, 744, 390, 320]) found.push(...(await viProblems(p.page, path, who, width)));
			expect([...new Set(found.map((f) => f.replace(/ \d+px /, ' ')))]).toEqual([]);
		} finally {
			await p.ctx.close();
		}
	});
}
