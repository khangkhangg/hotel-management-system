import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

test('the extras list in the side panel drops the browser list indent, so buttons line up with the panel title', () => {
	const src = readFileSync('src/routes/book/[slug]/manage/+page.svelte', 'utf8');
	expect(src).toMatch(/<ul class="stack plain">\s*\{#each extras/);
});
