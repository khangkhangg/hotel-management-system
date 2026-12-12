import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import MoreMenu from './MoreMenu.svelte';

const items = () => [
	{ label: 'Mark as no-show', onclick: vi.fn() },
	{ label: 'Cancel booking', onclick: vi.fn(), danger: true }
];

test('the menu is closed until the button is pressed, then lists its actions', async () => {
	render(MoreMenu, { label: 'More actions', items: items() });
	expect(screen.queryByRole('menuitem')).toBeNull();
	await fireEvent.click(screen.getByRole('button', { name: 'More actions' }));
	expect(screen.getAllByRole('menuitem').map((m) => m.textContent?.trim())).toEqual(['Mark as no-show', 'Cancel booking']);
});

test('a button at the left edge opens the menu to the right, so it is not cut off', async () => {
	vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(160);
	render(MoreMenu, { label: 'More actions', items: items() });
	const button = screen.getByRole('button', { name: 'More actions' });
	button.getBoundingClientRect = () => ({ left: 16, right: 60, top: 700, bottom: 744, width: 44, height: 44, x: 16, y: 700, toJSON: () => ({}) });
	await fireEvent.click(button);
	await vi.waitFor(() => expect(screen.getByRole('menu').getAttribute('style')).toMatch(/inset-inline-start: 16px/));
	vi.restoreAllMocks();
});

test('choosing an action runs it and closes the menu', async () => {
	const list = items();
	render(MoreMenu, { label: 'More actions', items: list });
	await fireEvent.click(screen.getByRole('button', { name: 'More actions' }));
	await fireEvent.click(screen.getByRole('menuitem', { name: 'Cancel booking' }));
	expect(list[1].onclick).toHaveBeenCalledTimes(1);
	expect(screen.queryByRole('menuitem')).toBeNull();
});

test('a disabled action shows its reason, stays in the menu and does nothing', async () => {
	const onclick = vi.fn();
	render(MoreMenu, { label: 'More actions', items: [{ label: 'Snooze 1 hour', onclick, disabled: true, hint: 'Past its target.' }] });
	await fireEvent.click(screen.getByRole('button', { name: 'More actions' }));
	const m = screen.getByRole('menuitem');
	expect(m.getAttribute('aria-disabled')).toBe('true');
	expect(m.textContent).toContain('Past its target.');
	await fireEvent.click(m);
	expect(onclick).not.toHaveBeenCalled();
	expect(screen.queryByRole('menuitem')).not.toBeNull();
});

test('Escape closes the menu and is kept from closing the panel around it', async () => {
	render(MoreMenu, { label: 'More actions', items: items() });
	await fireEvent.click(screen.getByRole('button', { name: 'More actions' }));
	const allowed = await fireEvent.keyDown(screen.getAllByRole('menuitem')[0], { key: 'Escape' });
	expect(allowed).toBe(false); // preventDefault was called
	expect(screen.queryByRole('menuitem')).toBeNull();
});

test('a click outside closes the menu', async () => {
	render(MoreMenu, { label: 'More actions', items: items() });
	await fireEvent.click(screen.getByRole('button', { name: 'More actions' }));
	await fireEvent.click(document.body);
	expect(screen.queryByRole('menuitem')).toBeNull();
});

test('a menu with no actions shows no button, so it cannot open an empty box', () => {
	render(MoreMenu, { label: 'More actions', items: [] });
	expect(screen.queryByRole('button', { name: 'More actions' })).toBeNull();
});

test('inside a side panel the menu stays within the panel, not at the screen edge', async () => {
	vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(300);
	const host = document.createElement('dialog');
	host.getBoundingClientRect = () => ({ left: 721, right: 1280, top: 0, bottom: 800, width: 559, height: 800, x: 721, y: 0, toJSON: () => ({}) });
	document.body.append(host);
	render(MoreMenu, { target: host, props: { label: 'More actions', items: items() } });
	const button = screen.getByRole('button', { name: 'More actions', hidden: true });
	button.getBoundingClientRect = () => ({ left: 740, right: 784, top: 20, bottom: 64, width: 44, height: 44, x: 740, y: 20, toJSON: () => ({}) });
	await fireEvent.click(button);
	await vi.waitFor(() => expect(screen.getByRole('menu', { hidden: true }).getAttribute('style')).toMatch(/inset-inline-start: 740px/));
	vi.restoreAllMocks();
	host.remove();
});

// A long menu from a row in the middle of a short screen fits neither way, and its first items left the screen.
test('a menu too tall for either side starts at the top of the screen', async () => {
	vi.spyOn(HTMLElement.prototype, 'offsetHeight', 'get').mockReturnValue(500);
	vi.spyOn(Element.prototype, 'getBoundingClientRect').mockReturnValue({ top: 380, bottom: 424, left: 900, right: 944 } as DOMRect);
	window.innerHeight = 768;
	render(MoreMenu, { label: 'More', items: [{ label: 'Details', onclick: () => {} }] });
	await fireEvent.click(screen.getByRole('button', { name: 'More' }));
	await waitFor(() => expect(screen.getByRole('menu').getAttribute('style')).toContain('inset-block-start: 4px'));
	vi.restoreAllMocks();
});
