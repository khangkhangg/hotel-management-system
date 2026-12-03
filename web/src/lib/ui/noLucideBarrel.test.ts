import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { expect, test } from 'vitest';

// The package root pulls in every icon (9 MB in the dev server). Import one icon by its own path instead.
const walk = (d: string): string[] => readdirSync(d, { withFileTypes: true }).flatMap((e) => (e.isDirectory() ? walk(join(d, e.name)) : /\.(svelte|ts)$/.test(e.name) ? [join(d, e.name)] : []));

test("no file imports from the '@lucide/svelte' package root", () => {
	const bad = walk('src').filter((f) => !f.endsWith('noLucideBarrel.test.ts') && /from '@lucide\/svelte'/.test(readFileSync(f, 'utf8')));
	expect(bad).toEqual([]);
});
