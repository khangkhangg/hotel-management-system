import { expect, test } from 'vitest';
import { timeLeft } from './countdown.ts';

const t = (key: string, p: Record<string, string | number> = {}) => `${key}:${p.h ?? ''}:${p.m ?? ''}`;
const now = Date.parse('2026-12-03T10:00:00Z');

test('time left rounds up to whole minutes and drops the hours when there are none', () => {
	expect(timeLeft('2026-12-03T12:30:00Z', now, t)).toBe('manage.timeLeft:2:30');
	expect(timeLeft('2026-12-03T10:00:01Z', now, t)).toBe('manage.minutesLeft::1');
});

test('there is nothing left once the time has passed', () => {
	expect(timeLeft('2026-12-03T10:00:00Z', now, t)).toBeNull();
});
