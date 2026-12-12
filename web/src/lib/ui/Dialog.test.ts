import { render } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { afterEach, expect, test, vi } from 'vitest';
import Dialog from './Dialog.svelte';
import SidePanel from './SidePanel.svelte';
import { applyLocale, loadLocale, t } from '#lib/i18n.ts';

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

test('the close button says the translated word in vi, not English', async () => {
	await loadLocale('vi');
	applyLocale('vi');
	const { container } = render(Dialog, { title: 'Report', open: true, children });
	const label = container.querySelector('header button')!.textContent!.trim();
	expect(label).toBe(t('common.close'));
	expect(label).not.toBe('Close');
	applyLocale('en');
});

// close() queues its event; a dialog opened again before it arrives must stay open.
test('a late close event from the last closing does not close a dialog that is open again', () => {
	const onclose = vi.fn();
	const { container } = render(Dialog, { title: 'Report', open: true, children, onclose });
	container.querySelector('dialog')!.dispatchEvent(new Event('close'));
	expect(onclose).not.toHaveBeenCalled();
});
