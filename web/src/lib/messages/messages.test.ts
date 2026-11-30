import { describe, expect, test } from 'vitest';
import { countOf, insertField, languageName, rowState, type Rule } from './messages.ts';

const rule = (r: Partial<Rule>): Rule => ({ kind: 'room_ready', enabled: false, always: false, locked: false, missing: [], days: 0, timed: false, channel: 'email', whatsapp: 'none', sent: 0, bounced: 0, filledIn: 0, reviews: 0, waiting: 0, ...r });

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
