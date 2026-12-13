import { readFileSync } from 'node:fs';
import { render } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { expect, test } from 'vitest';
import SidePanel from './SidePanel.svelte';

// "Send back to cleaning (5 to fix)" was cut on both sides at 390 px: footer buttons are nowrap, so a long label must be allowed to wrap on a phone.
test('phone footer buttons wrap a long label instead of overflowing', () => {
	const css = readFileSync('src/lib/ui/SidePanel.svelte', 'utf8');
	const phone = css.slice(css.indexOf('@media (width < 640px)'));
	expect(phone).toMatch(/footer :global\(\.button\) \{ white-space: normal/);
});

// Staff 44: Save sits in the footer, which is a sibling of the scrolling body, so a long panel never pushes it out of view.
test('the footer buttons sit outside the scrolling body', () => {
	const text = (s: string) => createRawSnippet(() => ({ render: () => `<p>${s}</p>` }));
	const save = createRawSnippet(() => ({ render: () => '<button class="primary">Save</button>' }));
	render(SidePanel, { title: 'Edit', open: true, children: text('A long form'), actions: save });
	const body = document.querySelector('.body')!;
	const footer = document.querySelector('footer')!;
	expect(footer.querySelector('button')?.textContent).toBe('Save');
	expect(body.contains(footer)).toBe(false);
	expect(body.parentElement).toBe(footer.parentElement);
	expect(readFileSync('src/lib/ui/SidePanel.svelte', 'utf8')).toMatch(/\.body \{[^}]*overflow-y: auto/s);
});

test('hidden labels stay inside the scrolling body, so they cannot stretch the dialog', async () => {
	const { readFileSync } = await import('node:fs');
	expect(readFileSync('src/lib/ui/SidePanel.svelte', 'utf8')).toMatch(/\.body \{[^}]*position: relative;/);
});
