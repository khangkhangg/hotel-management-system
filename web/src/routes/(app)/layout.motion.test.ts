import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

test('the screen fade-in is switched off for people who ask for less motion, so contrast checks never see mid-fade colours', () => {
	const src = readFileSync('src/routes/(app)/+layout.svelte', 'utf8');
	expect(src).toMatch(/@media \(prefers-reduced-motion: reduce\) \{\s*\.screen \{\s*animation: none;/);
});
