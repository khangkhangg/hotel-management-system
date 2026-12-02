/** Calls back with true while the rooms list is on screen. A sticky "Reserve" bar steps aside then, so it never covers a Select room button. Returns the clean-up. */
export function roomsSeen(onChange: (seen: boolean) => void): () => void {
	const list = typeof document === 'undefined' ? null : document.getElementById('rooms');
	if (!list || typeof IntersectionObserver === 'undefined') return () => {};
	const watcher = new IntersectionObserver((entries) => entries.forEach((e) => onChange(e.isIntersecting)));
	watcher.observe(list);
	return () => watcher.disconnect();
}
