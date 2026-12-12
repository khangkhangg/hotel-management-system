import { describe, expect, test } from 'vitest';
import { waitingCount, deskKinds, firstBlock, myRooms, ownerView, safeChanges, channelRow, clockTime, lateChats } from './roles.ts';
import type { Item } from '#lib/team/team.ts';
import type { Suggestion } from '#lib/prices/grid.ts';

const item = (kind: string, id: string, extra: Partial<Item> = {}): Item => ({
	kind, id, subject: kind + ' ' + id, role: 'owner', waitingMinutes: 5, pastTarget: false, money: null, owner: null, suggested: null, ...extra
});

describe('owner Today', () => {
	test('lists only the owner decisions, never a desk chore', () => {
		const items = [
			item('refund', '1'), item('price_exception', '2'), item('risky_booking', '3'),
			// even when a desk chore carries the owner role, it is not the owner's to answer
			...deskKinds.map((k, i) => item(k, 'd' + i)),
			item('chat', 'c', { role: 'front_desk' })
		];
		const v = ownerView(items);
		expect(v.needs.map((n) => n.kind)).toEqual(['refund', 'price_exception', 'risky_booking']);
		expect(v.needs.some((n) => deskKinds.includes(n.kind))).toBe(false);
	});

	test('a desk chore is counted in one line, not listed', () => {
		const v = ownerView([item('chat', 'a', { role: 'front_desk' }), item('chat', 'b', { role: 'front_desk', pastTarget: true }), item('arrival', 'c', { role: 'front_desk' })]);
		expect(v.needs).toEqual([]);
		expect(v.desk).toEqual({ waiting: 3, pastTarget: 1 });
	});

	test('with nothing waiting there are no needs and no desk line', () => {
		expect(ownerView([])).toEqual({ needs: [], desk: { waiting: 0, pastTarget: 0 } });
	});
});

describe('first block per role', () => {
	test('is the role decision', () => {
		expect(firstBlock('owner')).toBe('needs');
		expect(firstBlock('manager')).toBe('needs');
		expect(firstBlock('front_desk')).toBe('needs');
		expect(firstBlock('housekeeping')).toBe('rooms');
		expect(firstBlock('revenue')).toBe('prices');
	});
});

describe('housekeeping rooms', () => {
	const task = (room: string, assignedTo: string | null, status = 'open') => ({ id: room, roomId: 'r' + room, roomNumber: room, status, roomStatus: 'dirty', assignedTo });
	test('are mine only, arrivals first, done ones left out', () => {
		const rows = myRooms([task('207', 'me'), task('203', 'me'), task('205', 'me'), task('101', 'you'), task('102', 'me', 'done')], 'me', new Set(['r203']));
		expect(rows.map((r) => r.roomNumber)).toEqual(['203', '205', '207']);
		expect(rows[0].arrives).toBe(true);
	});
});

describe('revenue Today', () => {
	const s = (current: number, price: number, floor: number | null, ceiling: number | null): Suggestion => ({
		date: '2026-12-04', ratePlanId: 'p', ratePlanName: 'Flexible', roomType: 'Deluxe', current, price, occupancy: 50, competitor: null, reasons: [], held: '', sold: 0, floor, ceiling
	});
	test('safe changes are inside the limits and move the price by 15 percent or less', () => {
		const rows = [s(1000, 1100, 900, 1600), s(1000, 1200, 900, 1600), s(1000, 1700, 900, 1600), s(1000, 800, 900, 1600)];
		expect(safeChanges(rows)).toEqual([rows[0]]);
	});
});

describe('channel sync', () => {
	const at = '2026-11-27T03:40:00Z';
	test('a failed run is an owner row that opens Channels, anything else is no row', () => {
		expect(channelRow({ connected: true, provider: 'Beds24', state: 'error', at, message: 'Login failed', fix: '' })).toMatchObject({ kind: 'channel_sync', role: 'owner', subject: 'Beds24: Login failed' });
		for (const state of ['ok', 'never', 'off']) expect(channelRow({ connected: true, provider: 'x', state, at, message: '', fix: '' })).toBeNull();
		expect(channelRow(null)).toBeNull();
	});

	test('the time is the hotel clock in the shared 12 hour style', () => {
		expect(clockTime(at, 'Asia/Ho_Chi_Minh')).toBe('10:40 AM');
	});
});

test('chats past their target are found by reservation', () => {
	const it = (kind: string, id: string, pastTarget: boolean) => ({ kind, id, subject: '', role: 'front_desk', waitingMinutes: 0, pastTarget, money: null, owner: null, suggested: null });
	expect([...lateChats([it('chat', 'a', true), it('chat', 'b', false), it('refund', 'c', true)])]).toEqual(['a']);
});

describe('waitingCount', () => {
	test('counts only what nobody has picked up and is not the owner\'s to decide', () => {
		const someone = { id: 'p', name: 'Lan' };
		const w = waitingCount([item('chat', 'a', { role: 'front_desk' }), item('chat', 'b', { role: 'front_desk', owner: someone, pastTarget: true }), item('refund', 'c', { role: 'owner' }), item('chat', 'd', { role: 'front_desk', pastTarget: true })]);
		expect(w).toEqual({ waiting: 2, pastTarget: 1 });
	});
});
