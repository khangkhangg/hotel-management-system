import { expect, test } from 'vitest';
import { pastTargetOf } from './inbox.ts';

test('items past their target are found by kind and id, so the screen can refuse a snooze with the reason', () => {
	const late = pastTargetOf([{ items: [{ kind: 'chat', id: 'r1', pastTarget: true }, { kind: 'chat', id: 'r2', pastTarget: false }] }, { items: [{ kind: 'alert', id: 'a', pastTarget: true }] }]);
	expect([...late].sort()).toEqual(['alert/a', 'chat/r1']);
});
