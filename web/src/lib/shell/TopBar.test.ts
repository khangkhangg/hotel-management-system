import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

// At 320 px the owner's bar showed "Ho t..." for the hotel name: the logo must give way first.
test('the logo is hidden on the narrowest phones so the hotel name keeps its room', () => {
	const src = readFileSync('src/lib/shell/TopBar.svelte', 'utf8');
	expect(src).toMatch(/<span class="mark"><HotelLogo \/><\/span>/);
	expect(src).toMatch(/@media \(max-width: 359px\) \{\s*\.mark \{ display: none; \}/);
});
