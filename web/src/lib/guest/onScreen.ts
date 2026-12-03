/** A sliver under the top edge does not count: the button is gone for the reader, so a fixed bar should be back. */
export const TOP = '-80px 0px 0px 0px';

/** Svelte action: tells whether the element is on screen, so a fixed bar can give way to it. */
export function onScreen(node: Element, report: (on: boolean) => void) {
	const watcher = typeof IntersectionObserver === 'undefined' ? null : new IntersectionObserver((entries) => entries.forEach((e) => report(e.isIntersecting)), { rootMargin: TOP });
	watcher?.observe(node);
	return { destroy: () => watcher?.disconnect() };
}
