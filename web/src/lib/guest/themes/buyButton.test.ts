import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

// Where the choose button sits beside the price, a long Spanish or Portuguese label must wrap instead of spilling out in white.
test.each(['elegant', 'retreat'])('%s lets the price line and the choose button wrap', (theme) => {
	const css = readFileSync(`src/lib/guest/themes/${theme}/theme.css`, 'utf8');
	expect(css).toMatch(/\.buy > \.button \{[^}]*min-inline-size: min-content;[^}]*white-space: normal;/);
	expect(css).toMatch(/\.buy > p:has\(> strong\) \{\s*white-space: normal;/);
});
