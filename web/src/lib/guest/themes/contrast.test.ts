import { expect, test } from 'vitest';
import { lowPairs, mixOklch, ratio } from './contrast.ts';

test('ratio and mixOklch', () => {
	expect(ratio('#FFFFFF', '#000000')).toBeCloseTo(21, 5);
	expect(mixOklch('#000000', '#FFFFFF', 100)).toBe('#000000');
	expect(mixOklch('#1F5F4F', '#FFFFFF', 0)).toBe('#FFFFFF');
	// Half black and half white in oklch is L 0.5, which is #636363 in sRGB.
	expect(mixOklch('#000000', '#FFFFFF', 50)).toBe('#636363');
});

test('a planted low pair fails', () => {
	const css = ':root { --a: #777777; --b: var(--c); --c: #888888; }';
	expect(lowPairs(css, [['--a', '--b', 4.5]], '#1F5F4F')).toHaveLength(1);
});
