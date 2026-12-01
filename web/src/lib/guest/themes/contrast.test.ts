import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';
import { lowPairs, mixOklch, ratio } from './contrast.ts';
import { themeFor, themes } from './index.ts';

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

// The server takes a hotel colour only when white text on it has 4.5:1.
const carriesWhiteText = (hex: string) => ratio('#FFFFFF', hex) >= 4.5;
const steps = Array.from({ length: 16 }, (_, i) => (i * 17).toString(16).padStart(2, '0'));
const grid = steps.flatMap((r) => steps.flatMap((g) => steps.map((b) => `#${r}${g}${b}`.toUpperCase()))).filter(carriesWhiteText);
const brands = ['#1F5F4F', '#1D5C8F', '#6B3A6B', '#9A4B2B', '#0000FF', '#000000', ...grid];

const tokens = readFileSync('src/lib/tokens.css', 'utf8');

test('themeFor gives classic for an unknown or unbuilt name', () => {
	expect(themeFor('spa').name).toBe('classic');
	expect(themeFor(undefined).name).toBe('classic');
	expect(themeFor('constructor').name).toBe('classic');
});

test.each(Object.values(themes))('every pair of $name reaches its minimum with every accepted brand', (theme) => {
	const css = tokens + readFileSync(`src/lib/guest/themes/${theme.name}/theme.css`, 'utf8');
	expect(theme.pairs.length).toBeGreaterThan(0);
	expect(brands.flatMap((brand) => lowPairs(css, theme.pairs, brand))).toEqual([]);
});
