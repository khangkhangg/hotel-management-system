import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

// jsdom has no layout, so the rule is read from the source: the scale beside the bars must not push 14 columns past a 320px phone.
test.each(['src/lib/ui/OccupancyBars.svelte', 'src/lib/today/NightBars.svelte'])('%s lets its columns shrink beside the scale', (file) => {
	const src = readFileSync(file, 'utf8');
	expect(src).toMatch(/\.plot \{[^}]*grid-template-columns: auto minmax\(0, 1fr\)/);
});
test('the occupancy bars take columns that may shrink', () => {
	expect(readFileSync('src/lib/ui/OccupancyBars.svelte', 'utf8')).toMatch(/grid-auto-columns: minmax\(0, 1fr\)/);
});
