import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

// At 320 px the owner's bar showed "Ho t..." for the hotel name: the logo must give way first.
test('the logo is hidden on the narrowest phones so the hotel name keeps its room', () => {
	const src = readFileSync('src/lib/shell/TopBar.svelte', 'utf8');
	expect(src).toMatch(/<span class="mark"><HotelLogo \/><\/span>/);
	expect(src).toMatch(/@media \(width < 640px\) \{\s*\.mark \{ display: none; \}/);
});

test('a long hotel name stops at two lines, never breaks inside a word, and shows in full on hover', () => {
	const src = readFileSync('src/lib/shell/TopBar.svelte', 'utf8');
	expect(src).toMatch(/<span class="name" title=\{session\.propertyName\}>/);
	expect(src).toMatch(/-webkit-line-clamp: 2;/);
	expect(src).not.toMatch(/overflow-wrap: anywhere/);
});
