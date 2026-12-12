/** Keys the front desk can press anywhere. The help sheet lists this array. */
export const shortcuts = [
	{ key: '/', label: 'shortcuts.search' },
	{ key: 'n', label: 'shortcuts.new' },
	{ key: '?', label: 'shortcuts.help' },
	{ key: 'Escape', label: 'shortcuts.close' },
	{ key: 'Alt + ← →', label: 'shortcuts.moveStay' },
	{ key: 'Shift + ← →', label: 'shortcuts.resizeStay' },
] as const;

type Press = { key: string; target: EventTarget | null; ctrlKey?: boolean; metaKey?: boolean; altKey?: boolean };

/** What a key press means, or null when it should be left alone. `/` is handled by the search box itself. */
export function matchShortcut(e: Press, dialogOpen: boolean): 'new' | 'help' | null {
	if (e.ctrlKey || e.metaKey || e.altKey) return null;
	const el = e.target as HTMLElement | null;
	if (el && (/^(input|textarea|select)$/i.test(el.tagName) || el.isContentEditable)) return null;
	if (e.key === '?') return 'help';
	if (e.key === 'n' && !dialogOpen) return 'new';
	return null;
}
