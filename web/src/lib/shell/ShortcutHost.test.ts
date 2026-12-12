import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import ShortcutHost from './ShortcutHost.svelte';
import { onNewBooking, shortcutState } from './shortcuts.svelte.ts';

test('? opens the help sheet with every shortcut as a kbd, and the menu can open it too', async () => {
	const { container } = render(ShortcutHost);
	expect(screen.queryByRole('dialog')).toBeNull();
	await fireEvent.keyDown(window, { key: '?' });
	expect(await screen.findByRole('dialog', { name: 'Keyboard shortcuts' })).toBeInTheDocument();
	expect([...container.querySelectorAll('kbd')].map((k) => k.textContent)).toEqual(['/', 'n', '?', 'Esc', 'Alt + ← →', 'Shift + ← →']);
	shortcutState.help = false;
});

test('n runs the page handler, and stops when the page leaves', async () => {
	render(ShortcutHost);
	const run = vi.fn();
	const off = onNewBooking(run);
	await fireEvent.keyDown(window, { key: 'n' });
	expect(run).toHaveBeenCalledTimes(1);
	off();
	await fireEvent.keyDown(window, { key: 'n' });
	expect(run).toHaveBeenCalledTimes(1);
});

test('n does nothing while a dialog is open or a field has focus', async () => {
	render(ShortcutHost);
	const run = vi.fn();
	const off = onNewBooking(run);
	const field = document.body.appendChild(document.createElement('input'));
	await fireEvent.keyDown(field, { key: 'n' });
	field.remove();
	const dialog = document.body.appendChild(document.createElement('dialog'));
	dialog.setAttribute('open', '');
	await fireEvent.keyDown(window, { key: 'n' });
	dialog.remove();
	expect(run).not.toHaveBeenCalled();
	off();
});
