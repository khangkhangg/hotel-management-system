import { expect, test } from 'vitest';
import { notesOf, pastTargetOf } from './inbox.ts';

test('items past their target are found by kind and id, so the screen can refuse a snooze with the reason', () => {
	const late = pastTargetOf([{ items: [{ kind: 'chat', id: 'r1', pastTarget: true }, { kind: 'chat', id: 'r2', pastTarget: false }] }, { items: [{ kind: 'alert', id: 'a', pastTarget: true }] }]);
	expect([...late].sort()).toEqual(['alert/a', 'chat/r1']);
});

test('the note and draft a person left with an item are found by kind and id', () => {
	const notes = notesOf([{ items: [{ kind: 'chat', id: 'r1', note: 'Wants a late checkout', draft: 'Fine.' }, { kind: 'chat', id: 'r2' }, { kind: 'alert', id: 'a', note: '' }] }]);
	expect(notes).toEqual({ 'chat/r1': { note: 'Wants a late checkout', draft: 'Fine.' } });
});
