import { expect, test } from 'vitest';
import { buildInbox, kindCounts } from './inbox.ts';

const thread = (id: string, lastSender: string, lastAt: string) => ({ reservationId: id, code: 'C' + id, guest: 'G' + id, last: 'hi ' + id, lastSender, lastAt, unread: 1 });
const review = (id: string, reply: string, status = 'published') => ({ id, rating: 2, comment: 'cold room', name: 'Zed', reply, status, createdAt: '2026-11-24T09:00:00Z' });
const alert = (id: string, openedAt: string) => ({ id, checkKind: 'room_unassigned', subjectType: 'reservation', subjectId: 's' + id, severity: 'warning' as const, reason: { text: 'No room yet' }, action: null, status: 'open', targetRole: 'front_desk', openedAt });
const request = (id: string, createdAt: string) => ({ id, code: 'R' + id, guest: 'Q' + id, from: '2026-12-14', to: '2026-12-16', oldFrom: '2026-12-10', oldTo: '2026-12-12', note: 'Flight moved', createdAt, reservationId: 'res' + id });

test('it keeps only what needs an answer: guest messages not yet answered, reviews with no reply, open alerts, change requests', () => {
	const items = buildInbox({
		threads: [thread('1', 'guest', '2026-11-24T08:00:00Z'), thread('2', 'staff', '2026-11-24T07:00:00Z')],
		reviews: [review('a', ''), review('b', 'Thanks'), review('c', '', 'hidden')],
		alerts: [alert('x', '2026-11-24T10:00:00Z')],
		requests: [request('r', '2026-11-24T06:00:00Z')]
	});
	expect(items.map((i) => i.key)).toEqual(['request:r', 'message:1', 'review:a', 'alert:x']);
});

test('the one waiting longest comes first, whatever its kind', () => {
	const items = buildInbox({ threads: [thread('1', 'guest', '2026-11-24T09:00:00Z')], reviews: [review('a', '')], alerts: [alert('x', '2026-11-24T08:00:00Z')], requests: [] });
	expect(items.map((i) => i.at)).toEqual(['2026-11-24T08:00:00Z', '2026-11-24T09:00:00Z', '2026-11-24T09:00:00Z']);
});

test('counts say how many of each kind wait, and the total', () => {
	const items = buildInbox({ threads: [thread('1', 'guest', '2026-11-24T09:00:00Z')], reviews: [review('a', ''), review('d', '')], alerts: [], requests: [request('r', '2026-11-24T06:00:00Z')] });
	expect(kindCounts(items)).toEqual({ all: 4, message: 1, review: 2, alert: 0, request: 1 });
});
