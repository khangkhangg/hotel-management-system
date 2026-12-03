import { TOP } from './onScreen.ts';

/** Calls back with true while a "Select room" button is on screen. A sticky "Reserve" bar steps aside then, so it never covers one, and is back when none is in view. Returns the clean-up. */
export function roomsSeen(onChange: (seen: boolean) => void): () => void {
	const list = typeof document === 'undefined' ? null : document.getElementById('rooms');
	if (!list || typeof IntersectionObserver === 'undefined') return () => {};
	const on = new Set<Element>();
	const watcher = new IntersectionObserver((entries) => {
		entries.forEach((e) => (e.isIntersecting ? on.add(e.target) : on.delete(e.target)));
		onChange(on.size > 0);
	}, { rootMargin: TOP });
	list.querySelectorAll('[data-part="rate"] button').forEach((b) => watcher.observe(b));
	return () => watcher.disconnect();
}
