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
