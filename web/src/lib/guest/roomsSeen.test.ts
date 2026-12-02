import { afterEach, expect, test, vi } from 'vitest';
import { roomsSeen } from './roomsSeen.ts';

afterEach(() => {
	vi.unstubAllGlobals();
	document.body.innerHTML = '';
});

test('reports when the rooms list is on screen, so a sticky bar can step aside', () => {
	let fire: (e: { isIntersecting: boolean }[]) => void = () => {};
	const disconnect = vi.fn();
	vi.stubGlobal('IntersectionObserver', class { constructor(cb: typeof fire) { fire = cb; } observe() {} disconnect = disconnect; });
	document.body.innerHTML = '<ul id="rooms"></ul>';
	const seen: boolean[] = [];
	const stop = roomsSeen((v) => seen.push(v));
	fire([{ isIntersecting: true }]);
	fire([{ isIntersecting: false }]);
	stop();
	expect(seen).toEqual([true, false]);
	expect(disconnect).toHaveBeenCalled();
});

test('does nothing when there is no rooms list yet', () => {
	expect(() => roomsSeen(() => {})()).not.toThrow();
});
