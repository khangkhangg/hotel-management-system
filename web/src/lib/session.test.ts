import { expect, test } from 'vitest';
import { session } from '#lib/session.svelte.ts';

test('the signed-out note is only for someone who was signed in here before', () => {
	localStorage.removeItem('hadSession');
	expect(session.signInPath).toBe('/sign-in');
	localStorage.setItem('hadSession', '1');
	expect(session.signInPath).toBe('/sign-in?expired=1');
	localStorage.removeItem('hadSession');
});
