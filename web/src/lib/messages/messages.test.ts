import { describe, expect, test } from 'vitest';
import en from '../../../messages/en.json' with { type: 'json' };
import { lockedCount, countOf, insertField, languageName, rowState, type Rule } from './messages.ts';

const rule = (r: Partial<Rule>): Rule => ({ kind: 'room_ready', enabled: false, always: false, locked: false, missing: [], days: 0, timed: false, channel: 'email', sent: 0, bounced: 0, filledIn: 0, reviews: 0, waiting: 0, ...r });

describe('messages', () => {
	test('a field goes in at the caret and the caret lands after it', () => {
		expect(insertField('Hello , welcome', 'guest name', 6)).toEqual({ body: 'Hello {guest name}, welcome', caret: 18 });
	});

	test('Portuguese in a Brazilian hotel is named for Brazil', () => {
		expect(languageName('vi')).toBe('Vietnamese');
		expect(languageName('pt', 'BR')).toBe('Portuguese (Brazil)');
		expect(languageName('pt', 'VN')).toBe('Portuguese');
	});

	test('a row is always on, on, off, or locked with the reason', () => {
		expect(rowState(rule({ always: true, enabled: true }))).toBe('always');
		expect(rowState(rule({ enabled: true }))).toBe('on');
		expect(rowState(rule({}))).toBe('off');
		expect(rowState(rule({ locked: true, missing: ['vi'] }))).toBe('locked');
	});

	test('only the three messages that lead somewhere show a count', () => {
		expect(countOf(rule({ kind: 'checkin_invite', filledIn: 4 }))).toEqual({ key: 'msgs.count.filledIn', n: 4 });
		expect(countOf(rule({ kind: 'review_request', reviews: 2 }))).toEqual({ key: 'msgs.count.reviews', n: 2 });
		expect(countOf(rule({ kind: 'waiting_list', waiting: 0 }))).toEqual({ key: 'msgs.count.waiting', n: 0 });
		expect(countOf(rule({ kind: 'room_ready' }))).toBeNull();
	});
});


test('every message kind the server sends has a name and a timing line, so no raw key shows', () => {
	const words = en as Record<string, string>;
	for (const k of ['booking_confirmation', 'checkin_invite', 'reconfirm', 'room_ready', 'review_request', 'waiting_list', 'arrival_info']) {
		expect(words[`msgs.kind.${k}`], k).toBeTruthy();
		expect(words[`msgs.when.${k}`], k).toBeTruthy();
	}
});

test('read-only staff get one count of locked messages instead of the same line on every row', () => {
	expect(lockedCount([rule({ locked: true, missing: ['vi'] }), rule({ enabled: true }), rule({ locked: true, missing: ['ru'] })])).toBe(2);
});
