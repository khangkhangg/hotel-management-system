import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

// On /team at 320 px the card list scrolled sideways by 11 px because hidden labels ("More for ...") stick out of the box.
test('on a phone the table box does not scroll sideways, because rows are cards', () => {
	const css = readFileSync('src/lib/ui/DataTable.svelte', 'utf8');
	const phone = css.slice(css.indexOf('@media (width < 640px) {', css.indexOf('<style>')));
	expect(phone).toMatch(/\.wrap \{ overflow-x: hidden; \}/);
});
