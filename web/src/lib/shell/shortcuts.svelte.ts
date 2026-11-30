/** Shared by the header (help sheet) and the pages that have a New booking dialog. */
export const shortcutState = $state({ help: false, search: false });

let onNew: (() => void) | null = null;

/** A page calls this to say what the n key does there. Returns the function that takes it back. */
export function onNewBooking(fn: () => void): () => void {
	onNew = fn;
	return () => {
		if (onNew === fn) onNew = null;
	};
}

export const triggerNewBooking = () => onNew?.();
