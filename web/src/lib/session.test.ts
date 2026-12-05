import { expect, test } from 'vitest';
import { session } from '#lib/session.svelte.ts';

test('the signed-out note is only for someone who had a session', () => {
	session.current = null;
	expect(session.signInPath).toBe('/sign-in');
	session.current = { user: { id: 'u' } } as never;
	expect(session.signInPath).toBe('/sign-in?expired=1');
	session.current = null;
});
