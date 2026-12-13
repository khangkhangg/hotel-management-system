import { expect, test } from 'vitest';
import { buildToday, formatWait, leavingRows, leavingShown, leavingToday } from './today.ts';
import type { Room, Stay } from '#lib/booking/types.ts';

const today = '2026-11-25';
const now = new Date('2026-11-25T12:00:00Z');
const room = (number: string, status: string): Room => ({ id: 'room' + number, number, floor: 1, status, roomTypeId: 't1', roomTypeName: 'Deluxe' });
const stay = (guestName: string, over: Partial<Stay> = {}): Stay => ({
	id: 's-' + guestName, reservationId: 'r-' + guestName, code: 'C', status: 'confirmed', guestName, roomId: null, roomTypeId: 't1', roomTypeName: 'Deluxe',
	from: today, to: '2026-11-27', adults: 2, children: 0, total: 24000, currency: 'USD', source: 'direct', balance: 0, ...over
});
const said = (guest: string, minutesAgo: number, last = 'Hello?') => ({ reservationId: 'r-' + guest, guest, last, lastAt: new Date(now.getTime() - minutesAgo * 60000).toISOString() });
const rooms = [room('101', 'clean'), room('102', 'dirty')];

test('one row per guest, with every reason the desk has to act on', () => {
	const ana = stay('Ana', { balance: 24000 });
	const r = buildToday({ rooms, stays: [ana] }, [said('Ana', 40, 'Early check-in?')], today, now);
	expect(r.needs).toHaveLength(1);
	expect(r.needs[0].reasons.map((x) => x.kind)).toEqual(['no_room', 'owes', 'waiting']);
	expect(r.needs[0].reasons[2]).toMatchObject({ minutes: 40, text: 'Early check-in?' });
	expect(r.needs[0].open).toBe('assign');
});

test('an arrival with a clean room and nothing owed is ready, and goes to Arriving', () => {
	const dara = stay('Dara', { roomId: 'room101' });
	const r = buildToday({ rooms, stays: [dara] }, [], today, now);
	expect(r.needs).toEqual([]);
	expect(r.arriving.map((s) => s.guestName)).toEqual(['Dara']);
});

test('an arrival whose room is not ready needs the desk and is listed as a room not ready', () => {
	const eli = stay('Eli', { roomId: 'room102' });
	const r = buildToday({ rooms, stays: [eli] }, [], today, now);
	expect(r.needs[0].reasons).toEqual([{ kind: 'not_ready', room: '102', state: 'dirty' }]);
	expect(r.needs[0].open).toBe('checkin');
	expect(r.notReady.map((x) => x.room.number)).toEqual(['102']);
	expect(r.arriving).toEqual([]);
});

test('a guest leaving today with a balance needs settling; one leaving later only adds to the money to collect', () => {
	const fay = stay('Fay', { status: 'checked_in', from: '2026-11-23', to: today, roomId: 'room101', balance: 8500 });
	const hana = stay('Hana', { status: 'checked_in', from: '2026-11-24', to: '2026-11-28', roomId: 'room102', balance: 45000 });
	const r = buildToday({ rooms, stays: [hana, fay] }, [], today, now);
	expect(r.needs.map((n) => n.guest)).toEqual(['Fay']);
	expect(r.needs[0].reasons).toEqual([{ kind: 'leaves_owing', amount: 8500 }]);
	expect(r.needs[0].open).toBe('money');
	expect(r.inHouse.map((s) => s.guestName)).toEqual(['Fay', 'Hana']);
	expect(r.collect).toMatchObject({ amount: 53500, guests: 2, currency: 'USD' });
	expect(r.collect.stays).toHaveLength(2);
	// A guest who has not arrived owes on an open stay, but is not a guest here.
	const due = stay('Cy', { status: 'confirmed', from: today, to: '2026-11-28', roomId: 'room102', balance: 1000 });
	const both = buildToday({ rooms, stays: [hana, fay, due] }, [], today, now);
	expect([both.collect.amount, both.collect.guests, both.owedOpen]).toEqual([53500, 2, 54500]);
});

test('a guest waiting for an answer with nothing else to do gets a row that opens the reply', () => {
	const ivan = stay('Ivan', { from: '2026-11-28', to: '2026-11-30' });
	const r = buildToday({ rooms, stays: [ivan] }, [said('Ivan', 120, 'A cot, please')], today, now);
	expect(r.needs).toHaveLength(1);
	expect(r.needs[0]).toMatchObject({ guest: 'Ivan', open: 'reply' });
	expect(r.needs[0].reasons).toEqual([{ kind: 'waiting', minutes: 120, text: 'A cot, please' }]);
});

test('guests with more to do come first, then the one who has waited longest', () => {
	const a = stay('A');
	const b = stay('B', { roomId: 'room101' });
	const c = stay('C', { from: '2026-11-28', to: '2026-11-30' });
	const d = stay('D', { from: '2026-11-28', to: '2026-11-30' });
	const r = buildToday({ rooms, stays: [d, c, b, a] }, [said('B', 5), said('C', 90), said('D', 20)], today, now);
	expect(r.needs.map((n) => n.guest)).toEqual(['A', 'C', 'D', 'B']);
});

test('a wait reads as minutes, hours or days, whichever the desk thinks in', () => {
	expect([0, 1, 40, 59, 60, 119, 180, 47 * 60, 48 * 60, 50 * 60].map(formatWait)).toEqual(['0 min', '1 min', '40 min', '59 min', '1 h', '2 h', '3 h', '47 h', '2 days', '2 days']);
});

test('a chat past its target says so on its row', () => {
	const ivan = stay('Ivan', { from: '2026-11-28', to: '2026-11-30' });
	const r = buildToday({ rooms, stays: [ivan] }, [said('Ivan', 120, 'A cot')], today, now, new Set(['r-Ivan']));
	expect(r.needs[0].reasons).toEqual([{ kind: 'waiting', minutes: 120, text: 'A cot', late: true }]);
});

test('leaving today counts who is gone and who is still here', () => {
	const gone = stay('A', { from: '2026-11-23', to: today, status: 'checked_out' });
	const here = stay('B', { from: '2026-11-23', to: today, status: 'checked_in' });
	const later = stay('C', { from: '2026-11-23', to: '2026-11-27', status: 'checked_in' });
	expect(leavingToday({ rooms, stays: [gone, here, later] }, today)).toEqual({ gone: 1, total: 2, stillHere: 1 });
});

test('each leaving guest gets a row with the room, the leave time and whether they are gone', () => {
	const gone = stay('A', { from: '2026-11-23', to: today, status: 'checked_out', roomId: 'room101' });
	const here = stay('B', { from: '2026-11-23', to: today, status: 'checked_in', roomId: 'room102', balance: 5000 });
	const later = stay('C', { from: '2026-11-23', to: '2026-11-27', status: 'checked_in' });
	expect(leavingRows({ rooms, stays: [gone, here, later] }, today, '12:00')).toEqual([
		{ key: 's-B', id: 'r-B', guest: 'B', room: '102', leaveAt: '12:00', gone: false, owed: 5000 },
		{ key: 's-A', id: 'r-A', guest: 'A', room: '101', leaveAt: '12:00', gone: true, owed: 0 }
	]);
});

test('two rooms of one booking that leave today get different list keys', () => {
	const room1 = stay('A', { id: 's1', to: today, status: 'checked_in', roomId: 'room101' });
	const room2 = stay('A', { id: 's2', to: today, status: 'checked_in', roomId: 'room102' });
	const rows = leavingRows({ rooms, stays: [room1, room2] }, today, '12:00');
	expect(rows.map((r) => r.key)).toEqual(['s1', 's2']);
});

test('the leaving list hides guests who left and owe nothing, so 40 history rows do not bury the page', () => {
	const row = (key: string, gone: boolean, owed: number) => ({ key, id: key, guest: key, room: '', leaveAt: '12:00', gone, owed });
	const rows = [row('a', false, 0), row('b', true, 0), row('c', true, 900)];
	expect(leavingShown(rows).map((r) => r.key)).toEqual(['a', 'c']);
});

test('a long stay collects its whole balance on the card while the row owes only what is due', () => {
	const long = stay('Lan', { status: 'checked_in', from: '2026-11-01', balance: 0, fullBalance: 11000 });
	const r = buildToday({ rooms, stays: [long] }, [], today, now);
	expect(r.collect).toMatchObject({ amount: 11000, guests: 1 });
	expect(r.collect.stays).toHaveLength(1);
});

test('a guest who checked out before today is not one of today\'s departures', () => {
	const left = stay('Liam', { status: 'checked_out', from: '2026-11-24', to: today, leftEarlier: true });
	expect(leavingToday({ rooms, stays: [left] }, today)).toEqual({ gone: 0, total: 0, stillHere: 0 });
	expect(leavingRows({ rooms, stays: [left] }, today, '12:00')).toEqual([]);
});

test('a guest who checks out today is a departure even when booked for longer', () => {
	const gone = stay('Gus', { status: 'checked_out', from: today, to: '2026-11-28', leftToday: true });
	expect(leavingToday({ rooms: [], stays: [gone] }, today).total).toBe(1);
	expect(leavingRows({ rooms: [], stays: [gone] }, today, '12:00')).toHaveLength(1);
});
