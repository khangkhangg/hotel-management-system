import { expect, test, vi } from 'vitest';
import { toasts } from './toast.svelte.ts';

test('a message with Undo stays 8 seconds, a plain one 5', () => {
	vi.useFakeTimers();
	toasts.show('Stay changed.', { undo: { label: 'Undo', run: () => {} } });
	toasts.show('Saved.');
	vi.advanceTimersByTime(5000);
	expect(toasts.items.map((i) => i.message)).toEqual(['Stay changed.']);
	vi.advanceTimersByTime(2999);
	expect(toasts.items).toHaveLength(1);
	vi.advanceTimersByTime(1);
	expect(toasts.items).toHaveLength(0);
	vi.useRealTimers();
});
