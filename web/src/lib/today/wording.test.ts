import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

const en = JSON.parse(readFileSync('messages/en.json', 'utf8')) as Record<string, string>;
const page = readFileSync('src/routes/(app)/today/+page.svelte', 'utf8');

test('the leaving line adds something to the heading and says "All" when everyone left', () => {
	expect(en['today.leavingLine']).not.toMatch(/^Leaving today/);
	expect(page).toContain("leaving.stillHere === 0");
	expect(en['today.leavingAllGone']).toBe('All {total} have left.');
});

test('one idea has one name: desk needs, calendar arrivals and system alerts differ', () => {
	const names = [en['today.needsTitle'], en['calendar.attentionTitle'], en['attention.title']].map((s) => s.replace(/ \(\{count\}\)/, ''));
	expect(new Set(names).size).toBe(3);
	expect(names.filter((n) => /needs? (you|attention)/i.test(n))).toEqual([names[0]]);
});
