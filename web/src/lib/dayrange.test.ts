import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { expect, test } from 'vitest';

const walk = (dir: string): string[] => readdirSync(dir).flatMap((f) => (statSync(join(dir, f)).isDirectory() ? walk(join(dir, f)) : f.endsWith('.svelte') ? [join(dir, f)] : []));

// A date range glued with an English " to " stays English in every other language; use common.dayRange.
test('staff screens write a day range with common.dayRange, not a literal " to "', () => {
	const bad = walk('src/routes/(app)').filter((f) => /formatDay\([^)]*\)\}? to \$?\{?formatDay\(/.test(readFileSync(f, 'utf8')));
	expect(bad).toEqual([]);
});
