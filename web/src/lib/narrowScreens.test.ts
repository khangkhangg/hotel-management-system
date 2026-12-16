import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

const css = (file: string) => readFileSync(file, 'utf8');

// A grid track with a fixed minimum wider than a 320 px screen pushes the page sideways. min(…, 100%) lets it shrink.
test.each([
	['src/routes/(app)/money/reports/+page.svelte', '--hovercard-width'],
	['src/routes/(app)/+page.svelte', '--card-min']
])('%s: the %s tracks may shrink to the screen width', (file, token) => {
	const text = css(file);
	expect(text).toContain(`minmax(min(var(${token}), 100%), 1fr)`);
	expect(text).not.toContain(`minmax(var(${token}), 1fr)`);
});

test('the inbox filter chips may shrink so none sticks out on a 320 px phone', () => {
	const text = css('src/routes/(app)/inbox/+page.svelte');
	const phone = text.slice(text.indexOf('@media (width < 640px)'));
	expect(phone).toMatch(/\.filter button \{[^}]*min-inline-size: 0;/);
});
