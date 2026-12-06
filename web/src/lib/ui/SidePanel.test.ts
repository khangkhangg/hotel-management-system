import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

// "Send back to cleaning (5 to fix)" was cut on both sides at 390 px: footer buttons are nowrap, so a long label must be allowed to wrap on a phone.
test('phone footer buttons wrap a long label instead of overflowing', () => {
	const css = readFileSync('src/lib/ui/SidePanel.svelte', 'utf8');
	const phone = css.slice(css.indexOf('@media (width < 640px)'));
	expect(phone).toMatch(/footer :global(.button)s*{[^}]*white-space:s*normal/);
});
