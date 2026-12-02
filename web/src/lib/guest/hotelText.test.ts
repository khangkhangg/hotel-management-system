import { readdirSync, readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

// The hotel writes its own text, maybe in another script than the page (Arabic text on an English page, or the reverse).
// dir="auto" lets each paragraph run in its own direction, so the words do not come out in the wrong order.
test('every element that prints the hotel texts sets dir="auto"', () => {
	const files = (readdirSync('src/lib/guest', { recursive: true }) as string[]).filter((f) => f.endsWith('.svelte'));
	const bare: string[] = [];
	for (const f of files) {
		const source = readFileSync(`src/lib/guest/${f}`, 'utf8');
		for (const [tag] of source.matchAll(/<[a-z0-9]+(?: [^<>]*)?>(?=\{b\.siteText\('(?:tagline|description|policies)'\)\})/g)) if (!tag.includes('dir="auto"')) bare.push(`${f}: ${tag}`);
	}
	expect(bare).toEqual([]);
});
