/** A sliver at either edge does not count: the reader cannot use the button, so a fixed bar should be there. */
export const TOP = '-80px 0px 0px 0px';

/** Svelte action: tells whether the element is on screen, so a fixed bar can give way to it. */
export function onScreen(node: Element, report: (on: boolean) => void) {
	const watcher = typeof IntersectionObserver === 'undefined' ? null : new IntersectionObserver((entries) => entries.forEach((e) => report(e.intersectionRatio > 0.99)), { rootMargin: TOP, threshold: 1 });
	watcher?.observe(node);
	return { destroy: () => watcher?.disconnect() };
}
