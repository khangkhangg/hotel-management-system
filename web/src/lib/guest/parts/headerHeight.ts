/** Svelte action: keeps --guest-header-h on the root equal to the header's height, so sticky bars sit below it. */
export function headerHeight(node: HTMLElement, root: HTMLElement = document.documentElement) {
	const set = () => root.style.setProperty('--guest-header-h', `${node.offsetHeight}px`);
	set();
	// jsdom has no ResizeObserver; browsers all do.
	const watch = typeof ResizeObserver === 'undefined' ? undefined : new ResizeObserver(set);
	watch?.observe(node);
	return {
		destroy() {
			watch?.disconnect();
			root.style.removeProperty('--guest-header-h');
		}
	};
}
