import { expect, test } from 'vitest';
import { buildInbox, kindCounts, notHidden } from './inbox.ts';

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

import { workKey, ownersOf, inView } from './inbox.ts';

const msg = buildInbox({ threads: [thread('r1', 'guest', '2026-11-24T08:00:00Z')], reviews: [], alerts: [], requests: [] })[0];
const rev = buildInbox({ threads: [], reviews: [review('v1', '')], alerts: [], requests: [] })[0];
const me = { id: 'u1', name: 'Lan' };

test('an item has the address the work item API uses', () => {
	expect(workKey(msg)).toBe('chat/r1');
	expect(workKey(rev)).toBe('review_reply/v1');
});

test('owners are read from the team groups by address', () => {
	const owners = ownersOf([{ items: [{ kind: 'chat', id: 'r1', owner: me }, { kind: 'alert', id: 'a', owner: null }] }]);
	expect(owners).toEqual({ 'chat/r1': me });
});

test('mine, all and waiting split the queue by who has an item', () => {
	const owners = { 'chat/r1': me };
	expect(inView(msg, owners, me.id, 'mine')).toBe(true);
	expect(inView(rev, owners, me.id, 'mine')).toBe(false);
	expect(inView(msg, owners, me.id, 'waiting')).toBe(false);
	expect(inView(rev, owners, me.id, 'waiting')).toBe(true);
	expect(inView(msg, { 'chat/r1': { id: 'u2', name: 'Jun' } }, me.id, 'mine')).toBe(false);
	expect(inView(msg, owners, me.id, 'all')).toBe(true);
});

test('snoozed and closed items leave the list, found by the address the work item API uses', () => {
	const items = buildInbox({ threads: [thread('1', 'guest', '2026-11-24T08:00:00Z')], reviews: [review('a', '')], alerts: [alert('x', '2026-11-24T10:00:00Z')], requests: [] });
	expect(notHidden(items, ['chat/1', 'alert/x']).map((i) => i.key)).toEqual(['review:a']);
});
