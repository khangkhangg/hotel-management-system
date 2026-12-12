import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

const src = readFileSync('src/routes/book/[slug]/manage/+page.svelte', 'utf8');

test('the confirmation and cancel buttons are full width like the rest, so every button starts on one edge', () => {
	expect(src).toMatch(/<Button variant="quiet" block onclick=\{resend\}>/);
	expect(src).toMatch(/<Button variant="danger" block onclick=\{\(\) => \(confirming = true\)\}>/);
});

test('a cancelled booking does not offer to send the confirmation again', () => {
	expect(src).toMatch(/\{#if view\.status !== 'cancelled'\}<div class="link"><Button variant="quiet" block onclick=\{resend\}>/);
});

test('the page stays one reading column on a wide screen', () => {
	expect(src).toMatch(/max-inline-size: min\(var\(--page-width\), var\(--manage-width\)\)/);
});
