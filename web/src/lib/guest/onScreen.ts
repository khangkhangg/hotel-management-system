/** Svelte action: tells whether the element is on screen, so a fixed bar can give way to it. */
export function onScreen(node: Element, report: (on: boolean) => void) {
	const watcher = typeof IntersectionObserver === 'undefined' ? null : new IntersectionObserver((entries) => entries.forEach((e) => report(e.isIntersecting)));
	watcher?.observe(node);
	return { destroy: () => watcher?.disconnect() };
}
