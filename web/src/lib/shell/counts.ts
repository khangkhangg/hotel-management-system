import { api } from '#lib/api.ts';
import { buildInbox, inView, notHidden, ownersOf, type AlertRow, type ChangeRequest, type Review, type Thread } from '#lib/inbox/inbox.ts';
import { t } from '#lib/i18n.ts';
import type { Role } from '#lib/nav.ts';

export type Count = { text: string; danger?: boolean };
type Team = { groups: Parameters<typeof ownersOf>[0]; hidden?: string[]; rooms: { lateMinutes: number }[] };

/** What waits behind a menu item, by item id. A count that cannot be read is left out. */
export async function menuCounts(role: Role, get: <T>(path: string) => Promise<T> = api.get): Promise<Record<string, Count>> {
	const out: Record<string, Count> = {};
	if (role === 'housekeeping' || role === 'kitchen') return out;
	const read = <T>(path: string, when: boolean): Promise<T | null> => (when ? get<T>(path).catch(() => null) : Promise.resolve(null));
	const desk = role === 'manager' || role === 'front_desk';
	const leads = role === 'owner' || role === 'manager';
	const [threads, reviews, alerts, requests, team, prices] = await Promise.all([
		read<Thread[]>('/api/messages', desk),
		read<Review[]>('/api/reviews', role === 'manager'),
		read<AlertRow[]>('/api/alerts', desk),
		read<ChangeRequest[]>('/api/change-requests', desk),
		read<Team>('/api/team/now', desk || leads),
		read<{ risk: string }[]>('/api/suggestions', role !== 'front_desk')
	]);
	if (desk) {
		const items = notHidden(buildInbox({ threads: threads ?? [], reviews: reviews ?? [], alerts: alerts ?? [], requests: requests ?? [] }), team?.hidden ?? []);
		const owners = ownersOf(team?.groups ?? []);
		const waiting = items.filter((i) => inView(i, owners, '', 'waiting')).length;
		if (waiting) out.inbox = { text: String(waiting) };
	}
	// every open suggestion, the same number the Suggestions page and the Rates link show
	if (prices?.length) out.prices = { text: String(prices.length) };
	const late = leads ? team?.rooms?.filter((r) => r.lateMinutes > 0).length : 0;
	if (late) out.team = { text: late === 1 ? t('menu.roomLate') : t('menu.roomsLate', { n: late }), danger: true };
	return out;
}
