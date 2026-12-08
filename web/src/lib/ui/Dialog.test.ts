import { render } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { afterEach, expect, test, vi } from 'vitest';
import Dialog from './Dialog.svelte';
import SidePanel from './SidePanel.svelte';

afterEach(() => vi.unstubAllGlobals());

const children = createRawSnippet(() => ({ render: () => '<div><input aria-label="Name"></div>' }));
const touch = (coarse: boolean) => vi.stubGlobal('matchMedia', (q: string) => ({ matches: coarse && q.includes('coarse') }));

// A sheet that opens on a touch screen must not ring its first control.
for (const [name, Sheet] of [['Dialog', Dialog], ['SidePanel', SidePanel]] as const) {
	test(`${name} puts focus on the sheet itself on a touch screen`, () => {
		touch(true);
		const { container } = render(Sheet as typeof Dialog, { title: 'Report', open: true, children });
		expect(document.activeElement).toBe(container.querySelector('dialog'));
	});
}
