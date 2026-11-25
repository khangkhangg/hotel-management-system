import type { IconName } from './ui/Icon.svelte';

export type Role = 'owner' | 'manager' | 'front_desk' | 'revenue' | 'housekeeping';
export type NavItem = { id: string; label: string; icon: IconName; href: string };

export const roleLabels: Record<Role, string> = {
	owner: 'Owner',
	manager: 'Manager',
	front_desk: 'Front desk',
	revenue: 'Revenue',
	housekeeping: 'Housekeeping'
};
export const roles = Object.keys(roleLabels) as Role[];

const item = (id: string, label: string, icon: IconName, href: string): NavItem => ({ id, label, icon, href });

const all = {
	overview: item('overview', 'Overview', 'grid', '/'),
	reports: item('reports', 'Reports', 'chart', '/reports'),
	payouts: item('payouts', 'Payouts', 'card', '/payouts'),
	staff: item('staff', 'Staff', 'users', '/staff'),
	activity: item('activity', 'Activity', 'activity', '/activity'),
	calendar: item('calendar', 'Calendar', 'calendar', '/calendar'),
	messages: item('messages', 'Messages', 'chat', '/messages'),
	inbox: item('inbox', 'Inbox', 'chat', '/inbox'),
	automations: item('automations', 'Automatic actions', 'activity', '/settings/automations'),
	endOfDay: item('end-of-day', 'End of day', 'file', '/end-of-day'),
	priceGrid: item('price-grid', 'Price grid', 'tag', '/rates/grid'),
	today: item('today', 'Today', 'arrivals', '/today'),
	guests: item('guests', 'Guests', 'guests', '/guests'),
	bookingSite: item('booking-site', 'Booking site', 'link', '/booking-site'),
	payments: item('payments', 'Payments', 'card', '/payments'),
	rates: item('rates', 'Rates', 'tag', '/rates'),
	ratePlans: item('rate-plans', 'Rate plans', 'list', '/rate-plans'),
	channels: item('channels', 'Channels', 'link', '/channels'),
	syncLog: item('sync-log', 'Sync log', 'file', '/sync-log'),
	rooms: item('rooms', 'Rooms', 'bed', '/rooms'),
	issues: item('issues', 'Issues', 'alert', '/issues'),
	extras: item('extras', 'Extras', 'box', '/extras'),
	group: item('group', 'All properties', 'grid', '/group'),
	chainPlans: item('chain-plans', 'Chain plans', 'list', '/chain-plans'),
	yieldRules: item('yield', 'Yield rules', 'chart', '/yield'),
	reviewQueue: item('risk', 'Review queue', 'alert', '/risk'),
	promoCodes: item('promo-codes', 'Promo codes', 'tag', '/promo-codes'),
	pricing: item('pricing', 'Price suggestions', 'chart', '/pricing'),
	reviews: item('reviews', 'Reviews', 'chat', '/reviews'),
	branding: item('branding', 'Branding', 'tag', '/branding'),
	siteContent: item('site-content', 'Site content', 'file', '/site-content'),
	lost: item('lost-and-found', 'Lost and found', 'box', '/lost-and-found')
};

const menus: Record<Role, NavItem[]> = {
	owner: [all.today, all.calendar, all.payments, all.staff, all.activity],
	manager: [all.today, all.calendar, all.rooms, all.staff, all.activity],
	front_desk: [all.today, all.calendar, all.messages, all.guests, all.payments],
	revenue: [all.priceGrid, all.rates, all.ratePlans, all.channels, all.syncLog],
	housekeeping: [all.rooms, all.issues, all.lost]
};

// Screens a role may open that do not fit the five-item menu. The overview links to them.
const more: Record<Role, NavItem[]> = {
	owner: [all.overview, all.group, all.reports, all.chainPlans, all.channels, all.bookingSite, all.siteContent, all.branding, all.yieldRules, all.reviewQueue, all.promoCodes, all.pricing, all.reviews, all.payouts, all.lost, all.messages, all.inbox, all.endOfDay, all.priceGrid, all.automations, all.guests, all.rooms, all.issues, all.rates, all.ratePlans, all.extras],
	manager: [all.overview, all.guests, all.payments, all.issues, all.rates, all.ratePlans, all.extras, all.reports, all.chainPlans, all.channels, all.yieldRules, all.reviewQueue, all.promoCodes, all.pricing, all.reviews, all.payouts, all.lost, all.messages, all.inbox, all.endOfDay, all.priceGrid, all.automations],
	front_desk: [all.endOfDay, all.inbox, all.lost],
	revenue: [all.chainPlans, all.yieldRules, all.promoCodes, all.pricing],
	housekeeping: []
};
export const moreFor = (role: Role): NavItem[] => more[role];

const areas: [string, string, string[]][] = [
	['hotel', 'Hotel', ['/', '/group', '/guests', '/rooms', '/issues', '/extras', '/messages', '/inbox', '/settings/automations', '/lost-and-found']],
	['money', 'Prices and money', ['/payments', '/end-of-day', '/rates', '/rates/grid', '/rate-plans', '/chain-plans', '/yield', '/pricing', '/promo-codes', '/reports', '/payouts']],
	['online', 'Online and guests', ['/channels', '/booking-site', '/site-content', '/branding', '/reviews', '/risk']]
];

/** The screens outside the five-item menu, grouped by what they are for, so a long list stays easy to scan. */
export function moreGrouped(role: Role): { id: string; label: string; items: NavItem[] }[] {
	const items = moreFor(role);
	return areas
		.map(([id, label, hrefs]) => ({ id, label, items: hrefs.flatMap((h) => items.filter((i) => i.href === h)) }))
		.filter((g) => g.items.length > 0);
}

/** The menu for a role, in order. At most 5 items, so it fits the phone's bottom bar. */
export const itemsFor = (role: Role): NavItem[] => menus[role];

/** The screen a role lands on: the first item of its menu. */
export const homeFor = (role: Role): string => menus[role][0].href;

const matches = (href: string, path: string) => (href === '/' ? path === '/' : path === href || path.startsWith(href + '/'));

/** Whether a role's menu leads to the path (or to a page under it). */
export const allowed = (role: Role, path: string): boolean => [...menus[role], ...more[role]].some((i) => matches(i.href, path));

/** Screens that exist in this milestone. The rest open a placeholder. */
const built = ['/', '/today', '/staff', '/activity', '/calendar', '/guests', '/payments', '/rates', '/rate-plans', '/rooms', '/booking-site', '/issues', '/extras', '/group', '/reports', '/chain-plans', '/channels', '/sync-log', '/branding', '/site-content', '/yield', '/risk', '/promo-codes', '/pricing', '/messages', '/inbox', '/settings/automations', '/end-of-day', '/reviews', '/lost-and-found', '/payouts'];
export const isBuilt = (path: string): boolean => built.some((href) => matches(href, path));

// Every screen in the menus is built. A screen added to a menu before it exists is listed here with the milestone that builds it.
const milestones: [string[], string][] = [];

/** The milestone that builds a screen, for its placeholder. */
export const milestoneFor = (path: string): string => milestones.find(([hrefs]) => hrefs.some((h) => matches(h, path)))?.[1] ?? 'a later milestone';
