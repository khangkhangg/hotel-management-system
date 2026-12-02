import type { IconName } from './ui/Icon.svelte';

export type Role = 'owner' | 'manager' | 'front_desk' | 'revenue' | 'housekeeping' | 'kitchen';
export type NavItem = { id: string; label: string; icon: IconName; href: string };
export type Tab = { id: string; label: string; href: string; roles: Role[] };

export const roleLabels: Record<Role, string> = {
	owner: 'Owner',
	manager: 'Manager',
	front_desk: 'Front desk',
	revenue: 'Revenue',
	housekeeping: 'Housekeeping',
	kitchen: 'Kitchen'
};

export const roles = Object.keys(roleLabels) as Role[];

const item = (id: string, label: string, icon: IconName, href: string): NavItem => ({ id, label, icon, href });

const all = {
	reports: item('reports', 'Reports', 'chart', '/money/reports'),
	channels: item('channels', 'Channels', 'link', '/setup/channels'),
	// Housekeeping lands on the rooms screen. It is their home, so they have no separate Rooms item.
	roomsToday: item('rooms-today', 'Rooms', 'door', '/rooms'),
	overview: item('overview', 'Overview', 'dashboard', '/'),
	group: item('group', 'All properties', 'building', '/group'),
	today: item('today', 'Today', 'today', '/today'),
	yourRooms: item('your-rooms', 'Today', 'key', '/today'),
	calendar: item('calendar', 'Calendar', 'calendar', '/calendar'),
	inbox: item('inbox', 'Inbox', 'inbox', '/inbox'),
	guests: item('guests', 'Guests', 'guests', '/guests'),
	rooms: item('rooms', 'Rooms', 'bed', '/rooms'),
	prices: item('prices', 'Prices', 'tag', '/prices'),
	money: item('money', 'Money', 'card', '/money'),
	setup: item('setup', 'Setup', 'settings', '/setup'),
	issues: item('issues', 'Issues', 'alert', '/issues'),
	extras: item('extras', 'Extras', 'gift', '/extras'),
	lost: item('lost-and-found', 'Lost and found', 'lostfound', '/lost-and-found'),
	team: item('team', 'Team', 'users', '/team'),
	reviews: item('reviews', 'Reviews', 'star', '/reviews'),
	reviewQueue: item('risk', 'Review queue', 'flag', '/risk'),
	shift: item('shift', 'My shift', 'clock', '/shift'),
	kiosk: item('kiosk', 'Desk kiosk', 'tablet', '/kiosk'),
	mealsToday: item('meals', 'Meals today', 'coffee', '/meals'), meals: item('meals', 'Meals', 'utensils', '/meals'),
	dishes: item('dishes', 'Dishes', 'chef', '/meals/dishes'), buy: item('buy', 'Buy', 'basket', '/meals/buy')
};

const menus: Record<Role, NavItem[]> = {
	owner: [all.today, all.calendar, all.prices, all.reports],
	manager: [all.today, all.inbox, all.rooms, all.team],
	front_desk: [all.today, all.inbox, all.calendar, all.guests],
	revenue: [all.prices, all.channels, all.reports],
	housekeeping: [all.roomsToday, all.issues, all.lost],
	kitchen: [all.mealsToday, all.dishes, all.buy]
};

// Screens a role may open that do not fit the five-item menu. The overview links to them.
const more: Record<Role, NavItem[]> = {
	owner: [all.overview, all.group, all.inbox, all.rooms, all.guests, all.issues, all.extras, all.meals, all.lost, all.team, all.reviews, all.reviewQueue, all.money, all.channels, all.setup, all.shift, all.kiosk],
	manager: [all.overview, all.calendar, all.guests, all.issues, all.extras, all.meals, all.lost, all.reviews, all.reviewQueue, all.prices, all.reports, all.money, all.channels, all.setup, all.shift, all.kiosk],
	front_desk: [all.money, all.rooms, all.issues, all.meals, all.lost, all.extras, all.team, all.shift, all.kiosk],
	revenue: [all.today, all.shift],
	housekeeping: [all.yourRooms, all.shift],
	kitchen: [all.shift]
};

export const moreFor = (role: Role): NavItem[] => more[role];

const areas: [string, string, string[]][] = [
	['hotel', 'Hotel', ['/', '/today', '/group', '/calendar', '/inbox', '/rooms', '/guests', '/issues', '/extras', '/meals', '/lost-and-found']],
	['people', 'People', ['/team']],
	['feedback', 'Reviews and risk', ['/reviews', '/risk']],
	['admin', 'Money and setup', ['/prices', '/money', '/money/reports', '/setup/channels', '/setup']],
	['duty', 'Shift and desk', ['/shift', '/kiosk']]
];

/** The screens outside the five-item menu, grouped by what they are for, so a long list stays easy to scan. */
export function moreGrouped(role: Role): { id: string; label: string; items: NavItem[] }[] {
	const items = moreFor(role);
	return areas
		.map(([id, label, hrefs]) => ({ id, label, items: hrefs.flatMap((h) => items.filter((i) => i.href === h)) }))
		.filter((g) => g.items.length > 0);
}

const tab = (id: string, label: string, href: string, who: Role[]): Tab => ({ id, label, href, roles: who });
const om: Role[] = ['owner', 'manager'];
const omr: Role[] = ['owner', 'manager', 'revenue'];

/** One screen, several tabs. Each tab is open only to the roles that could open that page before the merge. */
export const tabs: Record<'/prices' | '/money' | '/setup' | '/team' | '/inbox' | '/meals', Tab[]> = {
	'/meals': [
		tab('today', 'Today', '/meals', ['owner', 'manager', 'front_desk', 'kitchen']),
		tab('orders', 'Orders', '/meals/orders', ['owner', 'manager', 'front_desk']),
		tab('dishes', 'Dishes', '/meals/dishes', ['owner', 'manager', 'front_desk', 'kitchen']),
		tab('buy', 'Buy', '/meals/buy', ['owner', 'manager', 'kitchen'])
	],
	'/inbox': [tab('inbox', 'Inbox', '/inbox', ['owner', 'manager', 'front_desk']), tab('messages', 'Messages', '/messages', ['owner', 'manager', 'front_desk']), tab('services', 'Service requests', '/inbox/services', ['owner', 'manager', 'front_desk'])],
	'/team': [tab('now', 'Now', '/team', ['owner', 'manager', 'front_desk']), tab('schedule', 'Schedule', '/team/schedule', om), tab('time-off', 'Time off', '/team/time-off', om)],
	'/prices': [
		tab('rates', 'Rates', '/prices/rates', omr),
		tab('plans', 'Rate plans', '/prices/plans', omr),
		tab('suggestions', 'Suggestions', '/prices/suggestions', omr),
		tab('yield', 'Yield rules', '/prices/yield', omr),
		tab('sales', 'Channels and sales', '/prices/sales', om),
		tab('sources', 'Revenue sources', '/prices/sources', om),
		tab('promo', 'Promo codes', '/prices/promo-codes', omr)
	],
	'/money': [
		tab('payments', 'Payments', '/money/payments', ['owner', 'manager', 'front_desk']),
		tab('statements', 'Statements', '/money/statements', ['owner', 'manager', 'front_desk']),
		tab('end-of-day', 'End of day', '/money/end-of-day', ['owner', 'manager', 'front_desk']),
		tab('invoices', 'Invoices', '/money/invoices', ['owner', 'manager', 'front_desk']),
		tab('payouts', 'Payouts', '/money/payouts', om),
		tab('reports', 'Reports', '/money/reports', omr),
		tab('profit', 'Profit', '/money/profit', ['owner'])
	],
	'/setup': [
		tab('checklist', 'Checklist', '/setup', om),
		tab('rules', 'Hotel rules', '/setup/rules', om),
		tab('staff', 'Staff', '/setup/staff', om),
		tab('activity', 'Activity', '/setup/activity', om),
		tab('checkout-rules', 'Check-out rules', '/setup/checkout-rules', om),
		tab('cash-float', 'Cash float', '/setup/cash-float', om),
		tab('food', 'Food budget and approvals', '/setup/food', om),
		tab('long-stay', 'Long stay', '/setup/long-stay', om),
		tab('booking-site', 'Booking site', '/setup/booking-site', ['owner']),
		tab('guest-details', 'Guest page details', '/setup/guest-details', ['owner']),
		tab('site-content', 'Site content', '/setup/site-content', ['owner']),
		tab('branding', 'Branding', '/setup/branding', ['owner']),
		tab('kiosk', 'Self check-in', '/setup/kiosk', ['owner']),
		tab('services', 'Services', '/setup/services', ['owner']),
		tab('room-qr', 'Room QR codes', '/setup/room-qr', om),
		tab('arrival', 'Arrival information', '/setup/arrival', om),
		tab('channels', 'Channels', '/setup/channels', omr),
		tab('sync-log', 'Sync log', '/setup/sync-log', omr),
		tab('invoicing', 'E-invoicing', '/setup/invoicing', ['owner']),
		tab('automations', 'Automatic actions', '/setup/automations', om),
		tab('chain-plans', 'Chain plans', '/setup/chain-plans', omr)
	]
};

// Setup has too many screens for one row of tabs, so they are grouped by job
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
	if (screenOf(path) !== '/setup') return [];
	const own = tabsFor(role, path);
	return Object.entries(setupGroups)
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
export const moreLabel = (role: Role): string => (role === 'housekeeping' ? 'Menu' : 'More');

/** The address of the menu item to mark for a path: the longest one that matches, so Money and Reports are not both marked. */
export const currentHref = (path: string, hrefs: string[]): string | undefined => hrefs.filter((h) => matches(h, path)).sort((a, b) => b.length - a.length)[0];

/** The name of a screen for a message: the menu item that holds the path, or its tab when no menu item does. */
export const screenName = (path: string): string | undefined => {
	const longest = (list: { href: string; label: string }[]) => list.filter((x) => matches(x.href, path)).sort((a, b) => b.href.length - a.href.length)[0]?.label;
	// a meals tab names itself, because the cook can open "Meals today" and not the Orders tab under it
	const meals = tabs['/meals'].find((x) => x.href !== '/meals' && matches(x.href, path))?.label;
	return meals ?? longest([...Object.values(menus).flat(), ...Object.values(more).flat()]) ?? longest(Object.values(tabs).flat());
};

/** The roles that may open a path, in the order of `roles`. */
export const rolesFor = (path: string): Role[] => roles.filter((r) => allowed(r, path));

/** The name of the screen a role starts on. */
export const homeName = (role: Role): string => screenName(homeFor(role)) ?? '';
