import { expect, test } from 'vitest';
import en from '../../../messages/en.json';

// The three desk-work counts come from three sources, so each label says what it counts.
test('the Inbox badge says it counts what waits for a reply', () => {
	expect(en['nav.inboxCount']).toBe('{n} waiting for a reply: messages, reviews, alerts and change requests');
});

test('the team and owner lines say not picked up yet', () => {
	expect(en['team.summary']).toContain('Not picked up yet: {waiting}');
	expect(en['today.deskLine']).toBe('Front desk, not picked up yet: {waiting}, {late} past target.');
});
