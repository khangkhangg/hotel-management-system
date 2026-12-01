import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { iconNames } from './Icon.svelte';
import { itemsFor, moreFor, roles } from '../nav';

const files = (dir: string): string[] =>
	readdirSync(dir).flatMap((f) => {
		const p = join(dir, f);
		return statSync(p).isDirectory() ? files(p) : p.endsWith('.svelte') ? [p] : [];
	});

describe('icons', () => {
	it('gives every sidebar entry its own icon', () => {
		const byId = new Map<string, string>();
		for (const r of roles) for (const i of [...itemsFor(r), ...moreFor(r)]) byId.set(i.id + i.label, i.icon);
		const seen = new Map<string, string>();
		const dupes: string[] = [];
		for (const [id, icon] of byId) {
			if (seen.has(icon)) dupes.push(`${seen.get(icon)} and ${id} use ${icon}`);
			seen.set(icon, id);
		}
		expect(dupes).toEqual([]);
	});

	it('has every icon name used in <Icon name=...>', () => {
		const used = new Set<string>();
		for (const f of files(join(__dirname, '..', '..'))) {
			for (const m of readFileSync(f, 'utf8').matchAll(/<Icon\b[^>]*?name=(?:"(\w+)"|\{([^}]*)\})/g)) {
				if (m[1]) used.add(m[1]);
				else for (const q of m[2].matchAll(/[?:]\s*'(\w+)'/g)) used.add(q[1]);
			}
		}
		expect(used.size).toBeGreaterThan(5);
		expect([...used].filter((n) => !(iconNames as string[]).includes(n))).toEqual([]);
	});
});
