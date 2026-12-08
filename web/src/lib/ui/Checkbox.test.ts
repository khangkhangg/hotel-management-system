import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

// The box is 20 px, but a thumb needs 44 px: the label reaches over the box with a 44 px area.
test('the tap area of a checkbox is the control height, not the 20 px box', () => {
	const css = readFileSync('src/lib/ui/Checkbox.svelte', 'utf8');
	expect(css).toMatch(/label::before \{[^}]*inline-size: var\(--control-height\)/);
});
