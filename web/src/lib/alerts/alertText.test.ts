import { expect, test } from 'vitest';
import { actionText, alertText, notReadyText } from './alertText.ts';
import type { Alert } from '#lib/booking/types.ts';

const a = (checkKind: string, facts: Record<string, unknown>): Alert => ({ id: '1', checkKind, severity: 'warning', reason: { text: 'SERVER ENGLISH', facts }, action: null, targetRole: 'x' }) as Alert;

test('alerts are written from their facts, so they follow the staff language', () => {
	expect(alertText(a('unpaid_arrival', { guest: 'Ana', balance: 9000, currency: 'USD' }))).toBe('Ana arrives today with $90.00 still to pay.');
	expect(alertText(a('unpaid_departure', { guest: 'Ana', balance: 9000, currency: 'USD' }))).toBe('Ana checks out today with $90.00 unpaid.');
	expect(alertText(a('repeat_issue', { room: '101', tickets: 3, days: 30 }))).toBe('Room 101 has had 3 maintenance tickets in 30 days.');
	expect(alertText(a('refund_waiting', { amount: 9000, currency: 'USD', reason: 'unhappy' }))).toBe('A refund of $90.00 waits for approval: unhappy.');
	expect(alertText(a('booking_review', { code: 'AB12', score: 80 }))).toBe('Booking AB12 looks risky (score 80). Check it, then approve or decline it.');
	expect(alertText(a('price_parity', { nights: 4 }))).toContain('4 nights');
	expect(alertText(a('reconfirm_missing', { name: 'Ana', code: 'AB12' }))).toContain('Ana has not reconfirmed booking AB12.');
});

test('an alert without the facts it needs keeps the server sentence', () => {
	expect(alertText(a('unpaid_arrival', {}))).toBe('SERVER ENGLISH');
	expect(alertText(a('something_new', { guest: 'Ana' }))).toBe('SERVER ENGLISH');
});

test('the alerts that carry an hour or a date are worded in 24 hour time and the project date style', () => {
	expect(alertText(a('room_not_ready', { guest: 'Ana', time: '14:00', room: '101', roomStatus: 'dirty' }))).toBe('Ana arrives at 14:00 and room 101 is dirty.');
	expect(alertText(a('late_checkout', { guest: 'Ana', room: '101', time: '11:00' }))).toBe('Ana is still in room 101 after 11:00, and another guest arrives there today.');
	expect(alertText(a('likely_no_show', { guest: 'Ana', code: 'AB12', time: '22:00' }))).toBe('Ana has not arrived by 22:00 and has not paid.');
	expect(alertText(a('out_of_order_clash', { room: '101', from: '2026-12-10', to: '2026-12-12', guest: 'Ana', code: 'AB12' }))).toBe("Room 101 is out of order from Dec 10 to Dec 12, but Ana's booking AB12 holds it.");
	expect(alertText(a('returning_guest', { guest: 'Ana', lastStay: '2026-10-02' }))).toBe('Ana has stayed before. The last stay ended Oct 2.');
	expect(alertText(a('tag_not_answered', { open: 2, author: 'Mai', hours: 4, snippet: 'call me' }))).toBe('2 tag(s) from Mai\'s note have no answer after 4 hours: "call me"');
});

test('a late payment and a channel problem are written from their facts', () => {
	expect(alertText(a('paid_late', { code: 'AB12', held: 9000, currency: 'USD', variant: 'cancelled' }))).toBe('Booking AB12 was paid late and is cancelled. $90.00 is held.');
	expect(alertText(a('paid_late', { code: 'AB12', held: 9000, currency: 'USD', variant: 'partial' }))).toBe('Booking AB12 was paid, but not the full amount. $90.00 is held.');
	expect(alertText(a('channel_trouble', { variant: 'failed', hours: 0 }))).toContain('last send');
	expect(alertText(a('channel_trouble', { variant: 'stale', hours: 5 }))).toContain('for 5 hours');
});

test('a room state is a sentence part, and a clean room is never called not ready', () => {
	expect(alertText(a('room_not_ready', { guest: 'Ana', time: '14:00', room: '106', roomStatus: 'inspect' }))).toBe('Ana arrives at 14:00 and room 106 is waiting for inspection.');
	expect(notReadyText('110', 'clean')).toBe('Room 110 is not ready.');
	expect(notReadyText('106', 'inspect')).toBe('Room 106 is not ready (waiting for inspection).');
	expect(notReadyText('101', 'dirty')).toBe('Room 101 is not ready (dirty).');
});

test('an action button is labelled from a key, so it follows the staff language', () => {
	const withAction = (action: Record<string, unknown>) => ({ ...a('x', {}), action }) as Alert;
	expect(actionText(withAction({ kind: 'assign_room', label: 'Assign room 108', params: { roomNumber: '108' } }))).toBe('Assign room 108');
	expect(actionText(withAction({ kind: 'open', label: 'Take payment at check-in' }))).toBe('Take payment at check-in');
	expect(actionText(withAction({ kind: 'open', label: 'A label from a newer server' }))).toBe('A label from a newer server');
});

import { readFileSync } from 'node:fs';
test('Vietnamese housekeeping and kitchen words mean what the English means', () => {
	const vi = JSON.parse(readFileSync('messages/staff.vi.json', 'utf8')) as Record<string, string>;
	expect(vi['today.hk.take']).not.toMatch(/^Nhận phòng/); // that is "guest check-in"
	expect(vi['meals.dishes.none']).not.toContain('món nào'); // that is "no dishes"
	expect(vi['rooms.startAnyway']).not.toBe('Vẫn bắt đầu');
});
