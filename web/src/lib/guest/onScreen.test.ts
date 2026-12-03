import { expect, test, vi } from 'vitest';
import { onScreen } from './onScreen.ts';

test('reports when the element enters and leaves the screen, and stops watching when it goes', () => {
	let notify: (entries: { isIntersecting: boolean }[]) => void = () => {};
	const disconnect = vi.fn();
	vi.stubGlobal('IntersectionObserver', class { constructor(cb: typeof notify) { notify = cb; } observe() {} disconnect = disconnect; });
	const seen: boolean[] = [];
	const action = onScreen(document.createElement('div'), (on) => seen.push(on));
	notify([{ isIntersecting: true }]);
	notify([{ isIntersecting: false }]);
	expect(seen).toEqual([true, false]);
	action.destroy();
	expect(disconnect).toHaveBeenCalled();
	vi.unstubAllGlobals();
});

test('does nothing where the browser cannot watch elements', () => {
	vi.stubGlobal('IntersectionObserver', undefined);
	const seen: boolean[] = [];
	onScreen(document.createElement('div'), (on) => seen.push(on)).destroy();
	expect(seen).toEqual([]);
	vi.unstubAllGlobals();
});
