import { afterAll, beforeAll, expect, test } from 'vitest';
import vi from '../../../messages/staff.vi.json' with { type: 'json' };
import { applyLocale, loadLocale } from '../i18n.ts';
import { formatMoney } from '../booking/money.ts';
import { formatWait } from '../today/today.ts';
import { notificationRows, type Note } from './notificationText.ts';

const note = (over: Partial<Note>): Note => ({ id: 'n', level: 'action_needed', key: 'k', title: '', body: '', actionURL: '/', count: 1, openedAt: null, resolvedAt: null, ...over });
const waits = (id: string, room: string, kind = 'housekeeping_task') =>
	note({ id, key: `workitem:${kind}:${id}:1`, title: 'An item waits past its target', body: `${room} has waited 45 minutes past the 15 minute target.`, actionURL: '/team' });

beforeAll(async () => {
	await loadLocale('vi');
	applyLocale('vi');
});
afterAll(() => applyLocale('en'));

test('a waiting item names its kind, in the staff language', () => {
	const [row] = notificationRows([waits('1', '107')]);
	expect(row.title).toContain(vi['team.kind.housekeeping_task']);
	expect(row.title + row.body).not.toMatch(/waits|waited|target/);
	expect(row.body).toContain('107');
});

test('waiting items of one kind are one row', () => {
	const rows = notificationRows([waits('1', '107'), waits('2', '112'), waits('3', 'Mai', 'chat')]);
	expect(rows).toHaveLength(2);
	expect(rows[0].ids).toEqual(['1', '2']);
	expect(rows[0].body).toContain('107, 112');
});

test('the server sentences are written again, with their names and numbers', () => {
	const say = (title: string, body = '') => notificationRows([note({ title, body })])[0];
	expect(say('A guest wrote about booking AB12').title).toContain('AB12');
	expect(say('A guest wrote about booking AB12').title).not.toContain('wrote');
	const room = say('Order rejected: Mai, room 101', 'Tell the guest. Nothing is cooked or charged.');
	expect(room.title + room.body).not.toMatch(/Order|rejected|room|Tell/);
	const alert = say('Mai arrives at 14:00 and room 101 is dirty.').title;
	expect(alert).toContain('101');
	expect(alert).not.toMatch(/arrives|dirty/);
});

test('words the app does not know stay as they are', () => {
	expect(notificationRows([note({ title: 'Something new', body: 'Typed by a person' })])[0]).toMatchObject({ title: 'Something new', body: 'Typed by a person' });
});

test('money in a server sentence is written the way the pages write it', () => {
	const [row] = notificationRows([note({ title: 'Mai arrives today with ₫400,000 still to pay.' })]);
	expect(row.title).toContain(formatMoney(400000, 'VND'));
	expect(row.title).not.toContain('400,000');
	const [usd] = notificationRows([note({ title: 'Typed $1,200.50 and THB 30.00, booking AB12' })]);
	expect(usd.title).toBe(`Typed ${formatMoney(120050, 'USD')} and ${formatMoney(3000, 'THB')}, booking AB12`);
});

test('a long wait is told in hours or days, not thousands of minutes', () => {
	const long = note({ key: 'workitem:chat:9:1', title: 'An item waits past its target', body: 'Mai has waited 3000 minutes past the 15 minute target. Nobody is on duty for it.' });
	const [one] = notificationRows([long]);
	expect(one.body).toContain(formatWait(3000));
	expect(one.body).not.toContain('3000');
	const [group] = notificationRows([waits('1', '107'), { ...long, id: '2', key: 'workitem:housekeeping_task:2:1' }, { ...long, id: '3', key: 'workitem:housekeeping_task:3:1' }]);
	expect(group.body).not.toContain('3000');
});


test('short and full amounts in server sentences are written again, in English too', () => {
	const [row] = notificationRows([note({ title: 'Mai arrives today with ₫1.5M still to pay, was ₫2,000,000 and $12.5K.' })]);
	expect(row.title).toContain(formatMoney(1500000, 'VND'));
	expect(row.title).toContain(formatMoney(2000000, 'VND'));
	expect(row.title).toContain(formatMoney(1250000, 'USD'));
});
