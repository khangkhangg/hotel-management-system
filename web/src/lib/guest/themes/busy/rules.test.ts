import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

test('the busy page names the rate plan behind each cancel rule, as the shared stay facts do', () => {
	const src = readFileSync('src/lib/guest/themes/busy/Home.svelte', 'utf8');
	expect(src).toMatch(/ruleLines\(info\.ratePlans\.filter/);
});
