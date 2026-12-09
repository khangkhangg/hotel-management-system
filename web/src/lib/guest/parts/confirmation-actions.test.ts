import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

test('the three buttons at the end of the confirmation are full width and share one edge', () => {
	const src = readFileSync('src/lib/guest/parts/Confirmation.svelte', 'utf8');
	expect(src).toMatch(/<Button variant="secondary" block onclick=\{\(\) => \(b\.moreEmail = true\)\}>/);
	expect(src).toMatch(/<Button block href=\{`\/book\/\$\{b\.slug\}\/manage`\}>/);
	expect(src).toMatch(/<Button variant="secondary" block href=\{`\/api\/public/);
});

test('under 640px a bank row stacks: label, full-width value, then a Copy button of the minimum touch size, in every theme', () => {
	const src = readFileSync('src/lib/guest/parts/Confirmation.svelte', 'utf8');
	const phone = src.slice(src.indexOf('@media (width < 640px)'));
	expect(phone).toMatch(/\[data-part='bank'\] > li\) \{[^}]*grid-template-columns: 1fr/);
	expect(phone).toMatch(/\[data-part='bank'\] > li > \.button\) \{[^}]*min-block-size: var\(--target-min\)/);
});
