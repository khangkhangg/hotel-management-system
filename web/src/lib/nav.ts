import { has, t } from './i18n.ts';
import type { IconName } from './ui/Icon.svelte';

export type Role = 'owner' | 'manager' | 'front_desk' | 'revenue' | 'housekeeping' | 'kitchen';
export type NavItem = { id: string; label: string; icon: IconName; href: string };
export type Tab = { id: string; label: string; href: string; roles: Role[] };

export const roleLabels: Record<Role, string> = {
	owner: t('role.owner'),
	manager: t('role.manager'),
	front_desk: t('role.front_desk'),
	revenue: t('role.revenue'),
	housekeeping: t('role.housekeeping'),
	kitchen: t('role.kitchen')
};

export const roles = Object.keys(roleLabels) as Role[];

const item = (id: string, icon: IconName, href: string): NavItem => ({ id, label: t(`nav.${id}`), icon, href });

const all = {
	reports: item('reports', 'chart', '/money/reports'),
	channels: item('channels', 'link', '/setup/channels'),
	// Housekeeping starts on their own Today, then the rooms screen.
	roomsToday: item('rooms-today', 'door', '/rooms'),
	overview: item('overview', 'dashboard', '/'),
	group: item('group', 'building', '/group'),
	today: item('today', 'today', '/today'),
	yourRooms: item('your-rooms', 'key', '/today'),
	calendar: item('calendar', 'calendar', '/calendar'),
	inbox: item('inbox', 'inbox', '/inbox'),
	guests: item('guests', 'guests', '/guests'),
	rooms: item('rooms', 'bed', '/rooms'),
	prices: item('prices', 'tag', '/prices'),
	money: item('money', 'card', '/money'),
	setup: item('setup', 'settings', '/setup'),
	issues: item('issues', 'alert', '/issues'),
	extras: item('extras', 'gift', '/extras'),
	lost: item('lost-and-found', 'lostfound', '/lost-and-found'),
	team: item('team', 'users', '/team'),
	reviews: item('reviews', 'star', '/reviews'),
	reviewQueue: item('risk', 'flag', '/risk'),
	shift: item('shift', 'clock', '/shift'),
	kiosk: item('kiosk', 'tablet', '/kiosk'),
	mealsToday: { ...item('meals', 'coffee', '/meals'), label: t('nav.meals-today') }, meals: item('meals', 'utensils', '/meals'),
	dishes: item('dishes', 'chef', '/meals/dishes'), buy: item('buy', 'basket', '/meals/buy')
};

const menus: Record<Role, NavItem[]> = {
	owner: [all.today, all.calendar, all.prices, all.reports],
	manager: [all.today, all.inbox, all.rooms, all.team],
	front_desk: [all.today, all.inbox, all.calendar, all.guests],
	revenue: [all.prices, all.channels, all.reports],
	housekeeping: [all.yourRooms, all.roomsToday, all.issues, all.lost],
	kitchen: [all.mealsToday, all.dishes, all.buy]
};

// Screens a role may open that do not fit the five-item menu. The overview links to them.
const more: Record<Role, NavItem[]> = {
	owner: [all.overview, all.group, all.inbox, all.rooms, all.guests, all.issues, all.extras, all.meals, all.lost, all.team, all.reviews, all.reviewQueue, all.money, all.channels, all.setup, all.shift, all.kiosk],
	manager: [all.overview, all.calendar, all.guests, all.issues, all.extras, all.meals, all.lost, all.reviews, all.reviewQueue, all.prices, all.reports, all.money, all.channels, all.setup, all.shift, all.kiosk],
	front_desk: [all.money, all.rooms, all.issues, all.meals, all.lost, all.extras, all.team, all.shift, all.kiosk],
	revenue: [all.today, all.shift],
	housekeeping: [all.shift],
	kitchen: [all.shift]
};

export const moreFor = (role: Role): NavItem[] => more[role];

const areas: [string, string[]][] = [
	['hotel', ['/', '/today', '/group', '/calendar', '/inbox', '/rooms', '/guests', '/issues', '/extras', '/meals', '/lost-and-found']],
	['people', ['/team']],
	['feedback', ['/reviews', '/risk']],
	['admin', ['/prices', '/money', '/money/reports', '/setup/channels', '/setup']],
	['duty', ['/shift', '/kiosk']]
];

/** The screens outside the five-item menu, grouped by what they are for, so a long list stays easy to scan. */
export function moreGrouped(role: Role): { id: string; label: string; items: NavItem[] }[] {
	const items = moreFor(role);
	return areas
		.map(([id, hrefs]) => ({ id, label: t(`nav.area.${id}`), items: hrefs.flatMap((h) => items.filter((i) => i.href === h)) }))
		.filter((g) => g.items.length > 0);
}

const tab = (id: string, href: string, who: Role[]): Tab => ({ id, label: t(`nav.tab.${id}`), href, roles: who });
const om: Role[] = ['owner', 'manager'];
const omr: Role[] = ['owner', 'manager', 'revenue'];

/** One screen, several tabs. Each tab is open only to the roles that could open that page before the merge. */
export const tabs: Record<'/prices' | '/money' | '/setup' | '/team' | '/inbox' | '/meals', Tab[]> = {
	'/meals': [
		tab('today', '/meals', ['owner', 'manager', 'front_desk', 'kitchen']),
		tab('orders', '/meals/orders', ['owner', 'manager', 'front_desk']),
		tab('dishes', '/meals/dishes', ['owner', 'manager', 'front_desk', 'kitchen']),
		tab('buy', '/meals/buy', ['owner', 'manager', 'kitchen'])
	],
	'/inbox': [tab('inbox', '/inbox', ['owner', 'manager', 'front_desk']), tab('messages', '/messages', ['owner', 'manager', 'front_desk']), tab('requests', '/inbox/services', ['owner', 'manager', 'front_desk'])],
	'/team': [tab('now', '/team', ['owner', 'manager', 'front_desk']), tab('schedule', '/team/schedule', om), tab('time-off', '/team/time-off', om)],
	'/prices': [
		tab('rates', '/prices/rates', omr),
		tab('plans', '/prices/plans', omr),
		tab('suggestions', '/prices/suggestions', omr),
		tab('yield', '/prices/yield', omr),
		tab('sales', '/prices/sales', om),
		tab('sources', '/prices/sources', om),
		tab('promo', '/prices/promo-codes', omr)
	],
	'/money': [
		tab('payments', '/money/payments', ['owner', 'manager', 'front_desk']),
		tab('statements', '/money/statements', ['owner', 'manager', 'front_desk']),
		tab('end-of-day', '/money/end-of-day', ['owner', 'manager', 'front_desk']),
		tab('invoices', '/money/invoices', ['owner', 'manager', 'front_desk']),
		tab('payouts', '/money/payouts', om),
		tab('reports', '/money/reports', omr),
		tab('profit', '/money/profit', ['owner'])
	],
	'/setup': [
		tab('checklist', '/setup', om),
		tab('rules', '/setup/rules', om),
		tab('staff', '/setup/staff', om),
		tab('activity', '/setup/activity', om),
		tab('checkout-rules', '/setup/checkout-rules', om),
		tab('cash-float', '/setup/cash-float', om),
		tab('food', '/setup/food', om),
		tab('long-stay', '/setup/long-stay', om),
		tab('booking-site', '/setup/booking-site', ['owner']),
		tab('guest-details', '/setup/guest-details', ['owner']),
		tab('site-content', '/setup/site-content', ['owner']),
		tab('branding', '/setup/branding', ['owner']),
		tab('kiosk', '/setup/kiosk', ['owner']),
		tab('services', '/setup/services', ['owner']),
		tab('room-qr', '/setup/room-qr', om),
		tab('arrival', '/setup/arrival', om),
		tab('channels', '/setup/channels', omr),
		tab('sync-log', '/setup/sync-log', omr),
		tab('invoicing', '/setup/invoicing', ['owner']),
		tab('automations', '/setup/automations', om),
		tab('chain-plans', '/setup/chain-plans', omr)
	]
};

// Setup has too many screens for one row of tabs, so they are grouped by job
// Prices has 7 tabs, too many for one row on a phone: set, automatic, results.
const priceGroups = { set: ['rates', 'plans', 'promo'], auto: ['suggestions', 'yield'], results: ['sales', 'sources'] };
const setupGroups = {
	hotel: ['checklist', 'rules', 'staff', 'activity'],
	daily: ['checkout-rules', 'cash-float', 'food', 'long-stay'],
	website: ['booking-site', 'guest-details', 'site-content', 'branding', 'kiosk', 'arrival', 'services', 'room-qr'],
	connections: ['channels', 'sync-log', 'invoicing', 'automations', 'chain-plans']
};

const matches = (href: string, path: string) => (href === '/' ? path === '/' : path === href || path.startsWith(href + '/'));

// A screen can hold more than one address: Messages is a tab inside Inbox.
const alsoOn: Partial<Record<keyof typeof tabs, string[]>> = { '/inbox': ['/messages'] };
const homeOf = (path: string) => Object.keys(alsoOn).find((s) => alsoOn[s as keyof typeof alsoOn]?.some((p) => matches(p, path))) ?? path;
const screenOf = (path: string) => (Object.keys(tabs) as (keyof typeof tabs)[]).find((s) => [s, ...(alsoOn[s] ?? [])].some((p) => matches(p, path)));

/** The tabs a role sees on the screen that holds this path, or none when the screen has no tabs. */
export function tabsFor(role: Role, path: string, longStay = false): Tab[] {
	// the kitchen's menu already is the meals screens, so a second row of tabs would repeat it
	const screen = role === 'kitchen' ? undefined : screenOf(path);
	return screen ? tabs[screen].filter((t) => t.roles.includes(role) && (t.id !== 'statements' || longStay)) : [];
}

/** The tabs of a Setup path by group, without the groups the role has no screen in. Other screens have none. */
export function groupsFor(role: Role, path: string): { id: string; tabs: Tab[] }[] {
	const groups = { '/setup': setupGroups, '/prices': priceGroups }[screenOf(path) as string];
	if (!groups) return [];
	const own = tabsFor(role, path);
	return Object.entries(groups)
		.map(([id, ids]) => ({ id, tabs: own.filter((t) => ids.includes(t.id)) }))
		.filter((g) => g.tabs.length);
}

/** The menu for a role, in order. At most 5 items, so it fits the phone's bottom bar. */
export const itemsFor = (role: Role): NavItem[] => menus[role];

/** The screen a role lands on: the first item of its menu. */
export const homeFor = (role: Role): string => menus[role][0].href;

/** The tab that holds a path: the longest tab address that matches, so /setup/staff is not the checklist. */
export const tabAt = (path: string): Tab | undefined => {
	const screen = screenOf(path);
	return screen && tabs[screen].filter((t) => matches(t.href, path)).sort((a, b) => b.href.length - a.href.length)[0];
};

/** Whether a role's menu leads to the path (or to a page under it), and, on a tabbed screen, the role has that tab. */
export const allowed = (role: Role, path: string): boolean => {
	// New booking is part of the calendar: the same roles open it.
	if (matches('/bookings', path)) return allowed(role, '/calendar');
	if (![...menus[role], ...more[role]].some((i) => matches(i.href, path) || matches(i.href, homeOf(path)) || (i.href === '/setup/channels' && screenOf(path) === '/setup')))
		return false;
	// shortcut: a bare screen address (/prices) is open to every role with the menu item; its page sends a role without the first tab to its own.
	const screen = screenOf(path);
	return !screen || path === screen || !!tabAt(path)?.roles.includes(role);
};

/** Screens that exist in this milestone. The rest open a placeholder. */
export const built = ['/', '/today', '/calendar', '/bookings', '/guests', '/rooms', '/prices', '/money', '/setup', '/inbox', '/messages', '/issues', '/extras', '/group', '/lost-and-found', '/reviews', '/risk', '/team', '/shift', '/kiosk', '/meals'];

export const isBuilt = (path: string): boolean => built.some((href) => matches(href, path));

// Every screen in the menus is built. A screen added to a menu before it exists is listed here with the milestone that builds it.
const milestones: [string[], string][] = [];

/** The milestone that builds a screen, for its placeholder. */
export const milestoneFor = (path: string): string => milestones.find(([hrefs]) => hrefs.some((h) => matches(h, path)))?.[1] ?? 'a later milestone';

export type Width = 'phone' | 'tablet' | 'desktop';

/** The three layouts: a bottom bar under 640, a rail under 1280, the full menu from 1280. */
export const widthOf = (px: number): Width => (px < 640 ? 'phone' : px < 1280 ? 'tablet' : 'desktop');

/** The last cell of the phone bar. Housekeeping has only a shift behind it, so it reads Menu. */
export const moreLabel = (role: Role): string => t(role === 'housekeeping' ? 'nav.menu' : 'nav.more');

/** The address of the menu item to mark for a path: the longest one that matches, so Money and Reports are not both marked. */
export const currentHref = (path: string, hrefs: string[]): string | undefined => hrefs.filter((h) => matches(h, path)).sort((a, b) => b.length - a.length)[0];

/** The name of a screen for a message: the menu item that holds the path, or its tab when no menu item does. */
export const screenName = (path: string): string | undefined => {
	const longest = (list: { href: string; label: string }[]) => list.filter((x) => matches(x.href, path)).sort((a, b) => b.href.length - a.href.length)[0]?.label;
	// a meals tab names itself, because the cook can open "Meals today" and not the Orders tab under it
	const meals = tabs['/meals'].find((x) => x.href !== '/meals' && matches(x.href, path))?.label;
	// Bookings has no menu item of its own (it opens from the Calendar and the search), so it names itself.
	if (matches('/bookings', path)) return t('bookings.title');
	// a Money tab names itself too: the manager can open Money and not Profit
	const money = tabs['/money'].find((x) => matches(x.href, path))?.label;
	return meals ?? money ?? longest([...Object.values(menus).flat(), ...Object.values(more).flat()]) ?? longest(Object.values(tabs).flat());
};

/** What a no-access page calls the screen: a role that can open the screen but not this tab is told about the tab. */
export const accessName = (role: Role, path: string): string | undefined => { const tab = tabAt(path); return tab && tabsFor(role, path).length ? tab.label : screenName(path); };

/** The roles that may open a path, in the order of `roles`. */
export const rolesFor = (path: string): Role[] => roles.filter((r) => allowed(r, path));

/** After View as: where to go when the page on screen is not open to the new role, else null. */
export const landingAfterViewAs = (role: Role, path: string): string | null => (allowed(role, path) ? null : homeFor(role));

/** The name of the screen a role starts on. */
export const homeName = (role: Role): string => screenName(homeFor(role)) ?? '';

// A role in the staff language; a role without a name shows readable.
export const roleName = (role: string) => (has(`role.${role}`) ? t(`role.${role}`) : role.replace(/_/g, ' '));

/** The name a no-access page uses: a Setup page names its own tab, because a manager can open some Setup pages and not others. */
export const deniedName = (path: string): string | undefined => (screenOf(path) === '/setup' ? tabAt(path)?.label : undefined) ?? screenName(path);
