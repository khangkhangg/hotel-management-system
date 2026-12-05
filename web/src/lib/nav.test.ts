import { describe, expect, test } from 'vitest';
import { accessName, allowed, built, deniedName, homeName, rolesFor, screenName, currentHref, moreLabel, widthOf, homeFor, isBuilt, itemsFor, landingAfterViewAs, milestoneFor, moreGrouped, moreFor, roles, tabsFor, groupsFor, roleLabels, tabs, type Role } from './nav.ts';

const labels = (role: Role) => itemsFor(role).map((i) => i.label);
const more = (role: Role) => moreFor(role).map((i) => i.label);
const tabLabels = (role: Role, path: string) => tabsFor(role, path).map((t) => t.label);

describe('labels come from message keys', () => {
	test('no menu item, more group, tab, area or role shows a missing key', () => {
		const labels = [
			...Object.values(roleLabels),
			...roles.flatMap((r) => [...itemsFor(r), ...moreFor(r), ...moreGrouped(r).flatMap((g) => [g.label, ...g.items.map((i) => i.label)]), moreLabel(r)].map((x) => (typeof x === 'string' ? x : x.label))),
			...Object.values(tabs).flat().map((x) => x.label)
		];
		expect(labels.filter((l) => /^(nav|role)\./.test(l))).toEqual([]);
		expect(labels).toContain('Front desk');
		expect(labels).toContain('Hotel rules');
	});
});

describe('menus', () => {
	test('each role gets the main menu its work needs', () => {
		expect(labels('owner')).toEqual(['Today', 'Calendar', 'Prices', 'Reports']);
		expect(labels('manager')).toEqual(['Today', 'Inbox', 'Rooms', 'Team']);
		expect(labels('front_desk')).toEqual(['Today', 'Inbox', 'Calendar', 'Guests']);
		expect(labels('revenue')).toEqual(['Prices', 'Channels', 'Reports']);
		expect(labels('housekeeping')).toEqual(['Today', 'Rooms', 'Issues', 'Lost and found']);
		expect(labels('kitchen')).toEqual(['Meals today', 'Dishes', 'Buy']);
	});

	test('a menu fits the phone bottom bar', () => {
		for (const role of roles) expect(itemsFor(role).length).toBeLessThanOrEqual(5);
	});

	test('every item has an icon, an address and a unique id', () => {
		const all = roles.flatMap((r) => [...itemsFor(r), ...moreFor(r)]);
		for (const i of all) expect(i.icon && i.href.startsWith('/') && i.id).toBeTruthy();
		const byId = new Map(all.map((i) => [i.id, i.href]));
		for (const i of all) expect(byId.get(i.id)).toBe(i.href);
	});

	test('the merged screens are menu items, the old ones are gone', () => {
		const everything = roles.flatMap((r) => [...itemsFor(r), ...moreFor(r)].map((i) => i.href));
		for (const old of ['/messages', '/payments', '/rates', '/rate-plans', '/staff', '/activity', '/channels', '/end-of-day', '/payouts', '/reports'])
			expect(everything, old).not.toContain(old);
	});
});

describe('more', () => {
	test('owners and managers reach the rest of the hotel from More', () => {
		expect(more('owner')).toEqual(['Overview', 'All properties', 'Inbox', 'Rooms', 'Guests', 'Issues', 'Extras', 'Meals', 'Lost and found', 'Team', 'Reviews', 'Review queue', 'Money', 'Channels', 'Setup', 'My shift', 'Desk kiosk']);
		expect(more('manager')).toEqual(['Overview', 'Calendar', 'Guests', 'Issues', 'Extras', 'Meals', 'Lost and found', 'Reviews', 'Review queue', 'Prices', 'Reports', 'Money', 'Channels', 'Setup', 'My shift', 'Desk kiosk']);
	});

	test('front desk, revenue and housekeeping keep a short More', () => {
		expect(more('front_desk')).toEqual(['Money', 'Rooms', 'Issues', 'Meals', 'Lost and found', 'Extras', 'Team', 'My shift', 'Desk kiosk']);
		expect(more('revenue')).toEqual(['Today', 'My shift']);
		expect(more('housekeeping')).toEqual(['My shift']);
		expect(more('kitchen')).toEqual(['My shift']);
	});

	test('a screen is never in a role menu and in its More at once', () => {
		for (const role of roles) {
			const menu = new Set(itemsFor(role).map((i) => i.id));
			for (const i of moreFor(role)) expect(menu.has(i.id), `${role}: ${i.id}`).toBe(false);
		}
	});

	test('More is grouped, with no screen twice and no empty group', () => {
		for (const role of roles) {
			const groups = moreGrouped(role);
			const hrefs = groups.flatMap((g) => g.items.map((i) => i.href));
			expect(new Set(hrefs).size, role).toBe(hrefs.length);
			expect([...hrefs].sort(), role).toEqual(moreFor(role).map((i) => i.href).sort());
			for (const g of groups) expect(g.items.length, `${role}: ${g.id}`).toBeGreaterThan(0);
		}
		expect(moreGrouped('owner').map((g) => g.label)).toEqual(['Hotel', 'People', 'Reviews and risk', 'Money and setup', 'Shift and desk']);
	});
});

describe('meals', () => {
	test('kitchen lands on Meals Today and sees no Orders tab', () => {
		expect(homeFor('kitchen')).toBe('/meals');
		expect(homeName('kitchen')).toBe('Meals today');
		// its menu already is these screens, so there is no second row of tabs
		expect(tabsFor('kitchen', '/meals')).toEqual([]);
		for (const open of ['/meals', '/meals/dishes', '/meals/buy', '/shift']) expect(allowed('kitchen', open), open).toBe(true);
		for (const shut of ['/', '/today', '/meals/orders', '/extras', '/guests', '/calendar', '/rooms', '/inbox', '/money', '/setup', '/team']) expect(allowed('kitchen', shut), shut).toBe(false);
	});

	test('each desk role gets the meals tabs its work needs, and others cannot open Meals', () => {
		expect(tabLabels('owner', '/meals')).toEqual(['Today', 'Orders', 'Dishes', 'Buy']);
		expect(tabLabels('manager', '/meals/buy')).toEqual(['Today', 'Orders', 'Dishes', 'Buy']);
		expect(tabLabels('front_desk', '/meals')).toEqual(['Today', 'Orders', 'Dishes']);
		expect(allowed('front_desk', '/meals/buy')).toBe(false);
		for (const role of ['revenue', 'housekeeping'] as Role[]) expect(allowed(role, '/meals'), role).toBe(false);
		// the no-access line must name the tab, not "Meals today", which the cook can open
		expect(screenName('/meals/orders')).toBe('Orders');
	});
});

describe('widths', () => {
	test('a width is a phone under 640, a tablet under 1280, a desktop from 1280', () => {
		expect([320, 390, 639].map(widthOf)).toEqual(['phone', 'phone', 'phone']);
		expect([640, 744, 1133, 1279].map(widthOf)).toEqual(['tablet', 'tablet', 'tablet', 'tablet']);
		expect([1280, 1440].map(widthOf)).toEqual(['desktop', 'desktop']);
	});

	test('the phone bar is four cells and a last cell that opens the rest, named Menu for housekeeping', () => {
		for (const role of roles) expect(itemsFor(role).length).toBeLessThanOrEqual(4);
		expect(moreLabel('housekeeping')).toBe('Menu');
		expect(moreLabel('owner')).toBe('More');
	});

	test('the marked item is the longest address that matches, so Money and Reports are not both marked', () => {
		const hrefs = ['/money', '/money/reports', '/'];
		expect(currentHref('/money/reports', hrefs)).toBe('/money/reports');
		expect(currentHref('/money/payments', hrefs)).toBe('/money');
		expect(currentHref('/', hrefs)).toBe('/');
	});
});

describe('a tab the role cannot open', () => {
	test('is named by the tab when the role can open the screen, so the page never says Prices is closed to someone who sees Prices', () => {
		expect(accessName('revenue', '/prices/sales')).toBe('Channels and sales');
		expect(accessName('front_desk', '/prices/sales')).toBe('Prices');
	});
});

describe('no access', () => {
	test('a screen is named from the menus or its tab, and the roles that open it are listed in order', () => {
		expect(screenName('/prices')).toBe('Prices');
		expect(screenName('/bookings')).toBe('Bookings');
		expect(screenName('/bookings/new')).toBe('Bookings');
		expect(screenName('/setup/staff')).toBe('Setup');
		expect(screenName('/prices/rates')).toBe('Prices');
		// a manager can open Money, so the Profit page must not say Money is closed
		expect(screenName('/money/profit')).toBe('Profit');
		expect(screenName('/money/payouts')).toBe('Payouts');
		expect(rolesFor('/prices')).toEqual(['owner', 'manager', 'revenue']);
		expect(homeName('front_desk')).toBe('Today');
		expect(homeName('revenue')).toBe('Prices');
	});
});

describe('tabs', () => {
	test('Prices has five tabs for the people who set prices, and Channels and sales with Revenue sources for owners and managers', () => {
		const five = ['Rates', 'Rate plans', 'Suggestions', 'Yield rules', 'Promo codes'];
		expect(tabLabels('revenue', '/prices/rates')).toEqual(five);
		// commission is for the people who answer for the money
		for (const role of ['owner', 'manager'] as Role[]) expect(tabLabels(role, '/prices/rates')).toEqual([...five.slice(0, 4), 'Channels and sales', 'Revenue sources', 'Promo codes']);
		expect(allowed('revenue', '/prices/sales')).toBe(false);
		expect(allowed('manager', '/prices/sales')).toBe(true);
		expect(allowed('revenue', '/prices/sources')).toBe(false);
		expect(allowed('owner', '/prices/sources')).toBe(true);
		expect(tabsFor('front_desk', '/prices/rates')).toEqual([]);
	});

	test('Money tabs follow what each role could open before', () => {
		expect(tabLabels('owner', '/money/payments')).toEqual(['Payments', 'End of day', 'Invoices', 'Payouts', 'Reports', 'Profit']);
		expect(tabLabels('manager', '/money/payments')).toEqual(['Payments', 'End of day', 'Invoices', 'Payouts', 'Reports']);
		expect(tabLabels('front_desk', '/money/payments')).toEqual(['Payments', 'End of day', 'Invoices']);
		expect(tabLabels('revenue', '/money/payments')).toEqual(['Reports']);
		expect(allowed('revenue', '/money/reports')).toBe(true);
	});

	test('Setup tabs follow what each role could open before', () => {
		expect(tabLabels('owner', '/setup')).toEqual(['Checklist', 'Hotel rules', 'Staff', 'Activity', 'Check-out rules', 'Cash float', 'Food budget and approvals', 'Long stay', 'Booking site', 'Guest page details', 'Site content', 'Branding', 'Self check-in', 'Services', 'Room QR codes', 'Arrival information', 'Channels', 'Sync log', 'E-invoicing', 'Automatic actions', 'Chain plans']);
		expect(tabLabels('manager', '/setup')).toEqual(['Checklist', 'Hotel rules', 'Staff', 'Activity', 'Check-out rules', 'Cash float', 'Food budget and approvals', 'Long stay', 'Room QR codes', 'Arrival information', 'Channels', 'Sync log', 'Automatic actions', 'Chain plans']);
		expect(tabLabels('revenue', '/setup')).toEqual(['Channels', 'Sync log', 'Chain plans']);
		expect(tabLabels('front_desk', '/setup')).toEqual([]);
	});

	test('Team has Schedule and Time off for owners and managers only', () => {
		for (const role of ['owner', 'manager'] as Role[]) expect(tabLabels(role, '/team/schedule')).toEqual(['Now', 'Schedule', 'Time off']);
		for (const role of ['front_desk', 'revenue', 'housekeeping'] as Role[]) expect(allowed(role, '/team/schedule')).toBe(false);
		expect(allowed('manager', '/team/time-off')).toBe(true);
	});

	test('other screens have no tabs', () => {
		expect(tabsFor('owner', '/rooms')).toEqual([]);
		expect(tabsFor('owner', '/guests')).toEqual([]);
	});

	test('a tab that is a role has it is allowed, and nothing more', () => {
		for (const role of roles)
			for (const path of ['/prices/rates', '/money/payments', '/setup']) {
				const own = tabsFor(role, path).map((t) => t.href);
				for (const href of own) expect(allowed(role, href), `${role} ${href}`).toBe(true);
			}
		expect(allowed('front_desk', '/money/payouts')).toBe(false);
		expect(allowed('front_desk', '/money/reports')).toBe(false);
		expect(allowed('front_desk', '/money/end-of-day')).toBe(true);
		expect(allowed('front_desk', '/rooms')).toBe(true); // read only: inspections and the cleaning state
		expect(allowed('revenue', '/money/payments')).toBe(false);
		expect(allowed('manager', '/setup/booking-site')).toBe(false);
		expect(allowed('manager', '/setup/guest-details')).toBe(false);
		expect(allowed('owner', '/setup/guest-details')).toBe(true);
		expect(allowed('manager', '/setup/branding')).toBe(false);
		expect(allowed('manager', '/setup/kiosk')).toBe(false);
		expect(allowed('front_desk', '/setup/kiosk')).toBe(false);
		expect(allowed('owner', '/setup/kiosk')).toBe(true);
		expect(allowed('revenue', '/setup/staff')).toBe(false);
		expect(allowed('revenue', '/setup/sync-log')).toBe(true);
		expect(allowed('owner', '/setup/sync-log')).toBe(true);
		expect(allowed('manager', '/setup/sync-log')).toBe(true);
		expect(allowed('front_desk', '/setup/sync-log')).toBe(false);
	});
});

describe('allowed', () => {
	test('a role may open only the addresses in its menus', () => {
		expect(allowed('front_desk', '/setup/staff')).toBe(false);
		expect(allowed('owner', '/setup/staff')).toBe(true);
		expect(allowed('manager', '/setup/activity')).toBe(true);
		expect(allowed('housekeeping', '/setup/activity')).toBe(false);
	});

	test('sub-pages follow their parent, and lookalike prefixes do not', () => {
		expect(allowed('manager', '/setup/staff/123')).toBe(true);
		expect(allowed('manager', '/setupx')).toBe(false);
	});

	test('the overview is for owners and managers only', () => {
		expect(allowed('owner', '/')).toBe(true);
		expect(allowed('manager', '/')).toBe(true);
		expect(allowed('front_desk', '/')).toBe(false);
	});

	test('a role with no extra screens is still refused the others', () => {
		expect(allowed('front_desk', '/prices/rates')).toBe(false);
		expect(allowed('housekeeping', '/guests')).toBe(false);
		expect(allowed('revenue', '/guests')).toBe(false); // docs/personas.md: revenue never works from a guest list
		expect(allowed('owner', '/arrivals')).toBe(false); // retired: /arrivals redirects to /today
	});
});

describe('home and milestones', () => {
	test('housekeeping and revenue open their own Today from More', () => {
		for (const role of ['housekeeping', 'revenue'] as Role[]) expect(allowed(role, '/today'), role).toBe(true);
	});

	test('home is the first menu item', () => {
		expect(homeFor('owner')).toBe('/today');
		expect(homeFor('front_desk')).toBe('/today');
		expect(homeFor('housekeeping')).toBe('/today');
		expect(homeFor('revenue')).toBe('/prices');
	});

	test('the first menu item of every role is a page that role may open', () => {
		for (const role of roles) expect(allowed(role, itemsFor(role)[0].href), role).toBe(true);
	});

	test('View as sends a role off a page it may not open to its own first menu item, and leaves allowed pages alone', () => {
		expect(landingAfterViewAs('kitchen', '/prices')).toBe('/meals');
		expect(landingAfterViewAs('housekeeping', '/guests')).toBe('/today');
		expect(landingAfterViewAs('revenue', '/rooms')).toBe('/prices');
		expect(landingAfterViewAs('front_desk', '/setup/rules')).toBe('/today');
		expect(landingAfterViewAs('manager', '/setup/booking-site')).toBe('/today');
		expect(landingAfterViewAs('owner', '/setup/booking-site')).toBeNull();
		expect(landingAfterViewAs('kitchen', '/meals/dishes')).toBeNull();
		for (const role of roles) expect(landingAfterViewAs(role, homeFor(role)), role).toBeNull();
	});

	test('every screen in every menu is built', () => {
		for (const role of roles) for (const i of [...itemsFor(role), ...moreFor(role)]) expect(isBuilt(i.href), `${role}: ${i.href}`).toBe(true);
	});

	test('no built screen is an orphan: some role reaches it from a menu or More', () => {
		for (const path of built) expect(roles.some((r) => allowed(r, path)), path).toBe(true);
	});

	test('a screen that is not built still names the milestone that builds it', () => {
		expect(milestoneFor('/somewhere-new')).toBe('a later milestone');
	});
});

describe('team', () => {
	test('owner, manager and front desk open Team now; revenue and housekeeping do not', () => {
		for (const role of ['owner', 'manager', 'front_desk'] as const) expect(allowed(role, '/team'), role).toBe(true);
		for (const role of ['revenue', 'housekeeping'] as const) expect(allowed(role, '/team'), role).toBe(false);
		expect(tabsFor('manager', '/team').map((x) => x.label)).toEqual(['Now', 'Schedule', 'Time off']);
	});
});

describe('menu and access agree', () => {
	test('every menu item opens for the role that has it', () => {
		for (const role of roles) for (const i of itemsFor(role)) expect(allowed(role, i.href), `${role}: ${i.href}`).toBe(true);
	});
});

describe('new booking page', () => {
	test('opens for the roles that open the calendar, and for no one else', () => {
		for (const r of roles) expect(allowed(r, '/bookings/new'), r).toBe(allowed(r, '/calendar'));
		expect(isBuilt('/bookings/new')).toBe(true);
	});
});

describe('messages tab', () => {
	test('Messages is a tab beside Inbox for the roles that open Inbox, and for nobody else', () => {
		for (const r of ['owner', 'manager', 'front_desk'] as const) {
			expect(tabsFor(r, '/messages').map((t) => t.label)).toEqual(['Inbox', 'Messages', 'Service requests']);
			expect(allowed(r, '/messages')).toBe(true);
			expect(tabsFor(r, '/inbox').map((t) => t.label)).toEqual(['Inbox', 'Messages', 'Service requests']);
		}
		for (const r of ['housekeeping', 'revenue'] as const) expect(allowed(r, '/messages')).toBe(false);
		expect(isBuilt('/messages')).toBe(true);
	});
});

test('Money has a Statements tab only for a hotel with a long stay plan', () => {
	expect(tabsFor('front_desk', '/money/payments', true).map((x) => x.label)).toEqual(['Payments', 'Statements', 'End of day', 'Invoices']);
	expect(tabsFor('front_desk', '/money/payments').map((x) => x.label)).toEqual(['Payments', 'End of day', 'Invoices']);
	expect(allowed('front_desk', '/money/statements')).toBe(true);
	expect(allowed('revenue', '/money/statements')).toBe(false);
});

describe('setup groups', () => {
	const grouped = (role: Role) => groupsFor(role, '/setup/channels').map((g) => [g.id, g.tabs.map((t) => t.label)]);
	test('the Setup screens are grouped by job, each in exactly one group', () => {
		expect(grouped('owner')).toEqual([
			['hotel', ['Checklist', 'Hotel rules', 'Staff', 'Activity']],
			['daily', ['Check-out rules', 'Cash float', 'Food budget and approvals', 'Long stay']],
			['website', ['Booking site', 'Guest page details', 'Site content', 'Branding', 'Self check-in', 'Services', 'Room QR codes', 'Arrival information']],
			['connections', ['Channels', 'Sync log', 'E-invoicing', 'Automatic actions', 'Chain plans']]
		]);
		for (const role of roles) expect(groupsFor(role, '/setup').flatMap((g) => g.tabs).length, role).toBe(tabsFor(role, '/setup').length);
	});
	test('a role sees only the groups that have a screen it may open', () => {
		expect(grouped('manager').map(([id]) => id)).toEqual(['hotel', 'daily', 'website', 'connections']);
		expect(grouped('revenue')).toEqual([['connections', ['Channels', 'Sync log', 'Chain plans']]]);
		expect(grouped('front_desk')).toEqual([]);
	});
	test('prices tabs are grouped so a phone never scrolls them sideways', () => {
		expect(groupsFor('owner', '/prices/rates').map((g) => g.id)).toEqual(['set', 'auto', 'results']);
		expect(groupsFor('revenue', '/prices/rates').map((g) => g.id)).toEqual(['set', 'auto']);
	});
	test('other screens keep one row of tabs', () => {
		expect(groupsFor('owner', '/money/reports')).toEqual([]);
	});
});

describe('arrival setup', () => {
	test('owner and manager open it; the other roles do not', () => {
		for (const role of ['owner', 'manager'] as Role[]) expect(allowed(role, '/setup/arrival'), role).toBe(true);
		for (const role of ['front_desk', 'revenue', 'housekeeping'] as Role[]) expect(allowed(role, '/setup/arrival'), role).toBe(false);
	});
});

test('a setup page that is denied names its own tab, not all of Setup', () => {
	expect(deniedName('/setup/branding')).toBe('Branding');
	expect(deniedName('/setup/booking-site')).toBe('Booking site');
	expect(deniedName('/prices/rates')).toBe('Prices');
});
