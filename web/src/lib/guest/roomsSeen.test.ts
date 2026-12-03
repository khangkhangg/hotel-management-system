import { afterEach, expect, test, vi } from 'vitest';
import { roomsSeen } from './roomsSeen.ts';

afterEach(() => {
	vi.unstubAllGlobals();
	document.body.innerHTML = '';
});

test('reports while a Select room button is on screen, not while only the list edge is', () => {
	let fire: (e: { target: Element; isIntersecting: boolean }[]) => void = () => {};
	const disconnect = vi.fn();
	vi.stubGlobal('IntersectionObserver', class { constructor(cb: typeof fire) { fire = cb; } observe() {} disconnect = disconnect; });
	document.body.innerHTML = '<ul id="rooms"><li data-part="rate"><button>a</button></li><li data-part="rate"><button>b</button></li></ul>';
	const [a, b] = [...document.querySelectorAll('button')];
	const seen: boolean[] = [];
	const stop = roomsSeen((v) => seen.push(v));
	fire([{ target: a, isIntersecting: true }]);
	fire([{ target: b, isIntersecting: true }]);
	fire([{ target: a, isIntersecting: false }]);
	fire([{ target: b, isIntersecting: false }]);
	stop();
	expect(seen).toEqual([true, true, true, false]);
	expect(disconnect).toHaveBeenCalled();
});

test('does nothing when there is no rooms list yet', () => {
	expect(() => roomsSeen(() => {})()).not.toThrow();
});
