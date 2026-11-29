import { describe, expect, test } from 'vitest';
import { insertField, languageName, rowState, type Rule } from './messages.ts';

const rule = (r: Partial<Rule>): Rule => ({ kind: 'room_ready', enabled: false, always: false, locked: false, missing: [], days: 0, timed: false, channel: 'email', whatsapp: 'none', sent: 0, bounced: 0, ...r });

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
});
