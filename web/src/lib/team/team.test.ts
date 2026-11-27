import { describe, expect, test } from 'vitest';
import { groupKey, reasonLine, waitText } from './team.ts';

describe('reasonLine', () => {
	test('turns reason codes into one line of words', () => {
		expect(reasonLine(['on_desk', 'speaks:en', 'lightest_load'])).toBe('On desk, speaks English, lightest load');
		expect(reasonLine(['can_cover'])).toBe('On shift, can cover the desk');
	});
	test('an unknown code is left out, never shown raw', () => {
		expect(reasonLine(['on_desk', 'mystery'])).toBe('On desk');
		expect(reasonLine([])).toBe('');
	});
	test('a language code the browser does not know falls back to the code', () => {
		expect(reasonLine(['speaks:zz'])).toContain('zz');
	});
});

describe('waitText', () => {
	test('minutes, then hours and minutes', () => {
		expect(waitText(9)).toBe('9 min');
		expect(waitText(60)).toBe('1 h');
		expect(waitText(135)).toBe('2 h 15 min');
	});
});

describe('groupKey', () => {
	test('the group title key follows the role', () => {
		expect(groupKey('manager')).toBe('team.group.manager');
		expect(groupKey('front_desk')).toBe('team.group.front_desk');
	});
});
