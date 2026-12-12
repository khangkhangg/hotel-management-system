import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

// A control or screen that fades in from a disabled or transparent state looks greyed out in a capture
// or on a slow phone. Colour moves only on hover, and screens and toasts slide without changing opacity.
const css = (file: string) => readFileSync(new URL(file, import.meta.url), 'utf8').replace(/\r/g, '');
const keyframes = (src: string, name: string) => src.match(new RegExp(`@keyframes ${name} \\{[\\s\\S]*?\\n\\t\\}`))?.[0] ?? '';

test('a button enabled at mount does not fade from its disabled colour', () => {
	const src = css('./Button.svelte');
	const base = src.match(/\n\t\.button \{[\s\S]*?\n\t\}/)?.[0] ?? '';
	expect(base).not.toMatch(/transition/);
});

test('screens and toasts do not fade their content in', () => {
	expect(keyframes(css('../../routes/(app)/+layout.svelte'), 'arrive')).not.toMatch(/opacity/);
	expect(keyframes(css('./Toaster.svelte'), 'rise')).not.toMatch(/opacity/);
});
