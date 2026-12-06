import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

test('the three buttons at the end of the confirmation are full width and share one edge', () => {
	const src = readFileSync('src/lib/guest/parts/Confirmation.svelte', 'utf8');
	expect(src).toMatch(/<Button variant="secondary" block onclick=\{\(\) => \(b\.moreEmail = true\)\}>/);
	expect(src).toMatch(/<Button block href=\{`\/book\/\$\{b\.slug\}\/manage`\}>/);
	expect(src).toMatch(/<Button variant="secondary" block href=\{`\/api\/public/);
});
