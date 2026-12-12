export type Toast = { id: number; message: string; undo?: { label: string; run: () => void } };

// Matches --duration-toast in tokens.css (5000ms). The timer lives here because CSS cannot dismiss a message.
const TOAST_MS = 5000;
// A message with Undo stays long enough to reach it.
const UNDO_MS = 8000;
const MOST = 3;

class Toasts {
	items = $state<Toast[]>([]);
	private next = 1;
	private timers = new Map<number, ReturnType<typeof setTimeout>>();

	show(message: string, options: { ms?: number; undo?: Toast['undo'] } = {}) {
		const id = this.next++;
		// the same news twice is one message; a message with Undo is its own action, so it stays
		for (const old of this.items) if (!options.undo && !old.undo && old.message === message) this.dismiss(old.id);
		this.items = [...this.items, { id, message, undo: options.undo }].slice(-MOST);
		this.arm(id, options.ms ?? (options.undo ? UNDO_MS : TOAST_MS));
	}

	private ms = new Map<number, number>();
	private arm(id: number, ms: number) {
		this.ms.set(id, ms);
		this.timers.set(id, setTimeout(() => this.dismiss(id), ms));
	}
	// Hovering or focusing a message stops its clock; leaving starts it again.
	hold(id: number) {
		clearTimeout(this.timers.get(id));
	}
	release(id: number) {
		if (this.ms.has(id)) this.arm(id, this.ms.get(id)!);
	}

	dismiss(id: number) {
		clearTimeout(this.timers.get(id));
		this.timers.delete(id);
		this.ms.delete(id);
		this.items = this.items.filter((t) => t.id !== id);
	}

	clear() {
		for (const id of [...this.timers.keys()]) this.dismiss(id);
	}
}

export const toasts = new Toasts();
