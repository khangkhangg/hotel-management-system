import { expect, test } from 'vitest';
import { alertText } from './alertText.ts';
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
