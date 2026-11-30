import type { Alert } from '#lib/booking/types.ts';

export type AlertRow = Alert & { openedAt: string };

export type Thread = { reservationId: string; code: string; guest: string; last: string; lastSender: string; lastAt: string; unread: number };
export type Review = { id: string; rating: number; comment: string; name: string; reply: string; status: string; createdAt: string };
export type ChangeRequest = { id: string; code: string; guest: string; from: string; to: string; oldFrom: string; oldTo: string; note: string; createdAt: string; reservationId: string };
export type Kind = 'message' | 'review' | 'alert' | 'request';

export type Item =
	| { key: string; kind: 'message'; at: string; data: Thread }
	| { key: string; kind: 'review'; at: string; data: Review }
	| { key: string; kind: 'alert'; at: string; data: AlertRow }
	| { key: string; kind: 'request'; at: string; data: ChangeRequest };

/** Everything that waits for the desk: unanswered guests, reviews with no reply, open alerts and date requests. The oldest comes first. */
export function buildInbox(src: { threads: Thread[]; reviews: Review[]; alerts: AlertRow[]; requests: ChangeRequest[] }): Item[] {
	const items: Item[] = [
		...src.requests.map((data): Item => ({ key: 'request:' + data.id, kind: 'request', at: data.createdAt, data })),
		...src.threads.filter((x) => x.lastSender === 'guest').map((data): Item => ({ key: 'message:' + data.reservationId, kind: 'message', at: data.lastAt, data })),
		...src.reviews.filter((x) => x.status === 'published' && x.reply === '').map((data): Item => ({ key: 'review:' + data.id, kind: 'review', at: data.createdAt, data })),
		...src.alerts.map((data): Item => ({ key: 'alert:' + data.id, kind: 'alert', at: data.openedAt, data }))
	];
	return items.sort((a, b) => a.at.localeCompare(b.at));
}

export const kindCounts = (items: Item[]) => ({
	all: items.length,
	message: items.filter((i) => i.kind === 'message').length,
	review: items.filter((i) => i.kind === 'review').length,
	alert: items.filter((i) => i.kind === 'alert').length,
	request: items.filter((i) => i.kind === 'request').length
});

export type Owner = { id: string; name: string };
export type View = 'all' | 'mine' | 'waiting';

const workKind = { message: 'chat', review: 'review_reply', request: 'date_change', alert: 'alert' } as const;

/** The address of an item in the work item API: `kind/id`. */
export const workKey = (i: Item) => `${workKind[i.kind]}/${i.kind === 'message' ? i.data.reservationId : i.data.id}`;

/** Who holds each item, read from the groups of `/api/team/now`. */
export const ownersOf = (groups: { items: { kind: string; id: string; owner: Owner | null }[] }[]) => {
	const out: Record<string, Owner> = {};
	for (const g of groups) for (const x of g.items) if (x.owner) out[`${x.kind}/${x.id}`] = x.owner;
	return out;
};

/** What the person who gave an item wrote with it, by kind and id. */
export const notesOf = (groups: { items: { kind: string; id: string; note?: string; draft?: string }[] }[]) => {
	const out: Record<string, { note: string; draft: string }> = {};
	for (const g of groups) for (const x of g.items) if (x.note || x.draft) out[`${x.kind}/${x.id}`] = { note: x.note ?? '', draft: x.draft ?? '' };
	return out;
};

/** The items past their first-answer target, read from the groups of `/api/team/now`. They cannot be snoozed. */
export const pastTargetOf = (groups: { items: { kind: string; id: string; pastTarget?: boolean }[] }[]) =>
	new Set(groups.flatMap((g) => g.items.filter((x) => x.pastTarget).map((x) => `${x.kind}/${x.id}`)));

export const inView =(i: Item, owners: Record<string, Owner>, me: string, view: View) => {
	const o = owners[workKey(i)];
	return view === 'all' || (view === 'mine' ? o?.id === me : !o);
};

/** Drops the items the work item API reports as snoozed or closed. */
export const notHidden = (items: Item[], hidden: string[]) => items.filter((i) => !hidden.includes(workKey(i)));
