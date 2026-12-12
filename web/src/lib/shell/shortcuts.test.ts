import { expect, test } from 'vitest';
import { matchShortcut, shortcuts } from './shortcuts.ts';

const press = (key: string, target: Partial<HTMLElement> = { tagName: 'BODY' }, mods = {}) => ({ key, target: target as EventTarget, ...mods });

test('n means new booking and ? means help', () => {
	expect(matchShortcut(press('n'), false)).toBe('new');
	expect(matchShortcut(press('?'), false)).toBe('help');
	expect(matchShortcut(press('x'), false)).toBeNull();
});

test('keys are ignored while typing in a field', () => {
	for (const tagName of ['INPUT', 'TEXTAREA', 'SELECT']) expect(matchShortcut(press('n', { tagName }), false)).toBeNull();
	expect(matchShortcut(press('?', { tagName: 'DIV', isContentEditable: true }), false)).toBeNull();
});

test('new booking is ignored while a dialog is open, help is not', () => {
	expect(matchShortcut(press('n'), true)).toBeNull();
	expect(matchShortcut(press('?'), true)).toBe('help');
});

test('browser shortcuts with Ctrl, Meta or Alt are left alone', () => {
	expect(matchShortcut(press('n', undefined, { ctrlKey: true }), false)).toBeNull();
	expect(matchShortcut(press('n', undefined, { metaKey: true }), false)).toBeNull();
	expect(matchShortcut(press('?', undefined, { altKey: true }), false)).toBeNull();
});

test('the help list names every shortcut', () => {
	expect(shortcuts.map((s) => s.key)).toEqual(['/', 'n', '?', 'Escape', 'Alt + ← →', 'Shift + ← →']);
});
