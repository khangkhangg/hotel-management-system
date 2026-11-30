import { api, ApiError } from '../api.ts';

type Item = { path: string; body?: unknown; key?: string };

/**
 * Clock actions made with no connection. They stay on this phone, one list per person,
 * and go out in the order they were made when the connection is back.
 */
class Pending {
	items = $state<Item[]>([]);
	#key = '';
	#busy = false;

	/** Starts watching for the connection. Returns the function that stops it. */
	start(user: string, onsent: () => void): () => void {
		this.#key = `hotel.duty.pending.${user}`;
		try {
			const v = JSON.parse(localStorage.getItem(this.#key) ?? '[]');
			this.items = Array.isArray(v) ? v : [];
		} catch {
			this.items = [];
		}
		const up = () => void this.flush().then((n) => n && onsent());
		window.addEventListener('online', up);
		up();
		return () => window.removeEventListener('online', up);
	}

	#save() {
		try {
			localStorage.setItem(this.#key, JSON.stringify(this.items));
		} catch {
			/* storage blocked: the list lasts until the page closes */
		}
	}

	/** Sends now. A lost connection keeps the action and answers false. The server refusing it throws. */
	async post(path: string, body?: unknown): Promise<boolean> {
		if (this.items.length === 0) {
			try {
				await api.post(path, body);
				return true;
			} catch (e) {
				if (e instanceof ApiError) throw e;
			}
		}
		this.items = [...this.items, { path, body, key: crypto.randomUUID() }];
		this.#save();
		return false;
	}

	/** Sends what waits. A refused action is dropped, a lost connection stops the run. Answers how many went out. */
	async flush(): Promise<number> {
		if (this.#busy || this.items.length === 0) return 0;
		this.#busy = true;
		let sent = 0;
		try {
			while (this.items.length > 0) {
				try {
					await api.post(this.items[0].path, this.items[0].body, this.items[0].key);
				} catch (e) {
					if (!(e instanceof ApiError) || e.status === 401) break;
				}
				this.items = this.items.slice(1);
				sent++;
			}
		} finally {
			this.#busy = false;
			this.#save();
		}
		return sent;
	}
}

export const pending = new Pending();
