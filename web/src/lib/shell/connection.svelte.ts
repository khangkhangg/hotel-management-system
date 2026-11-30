import { flush, loadQueue, saveQueue, sendChange, type Change } from '../housekeeping/queue.ts';

/** Whether this device has a connection, and the changes it keeps for later, whichever screen made them. */
class Connection {
	online = $state(true);
	kept = $state<Change[]>([]);
	/** Changes the server would not take, until the person has seen the list. */
	refused = $state<Change[]>([]);
	#user = '';

	/** Starts watching. Returns the function that stops it. */
	start(user: string): () => void {
		this.#user = user;
		const up = () => (this.online = true);
		const down = () => (this.online = false);
		const read = () => this.refresh();
		this.online = navigator.onLine;
		read();
		window.addEventListener('online', up);
		window.addEventListener('offline', down);
		window.addEventListener('storage', read);
		const timer = setInterval(read, 1000); // a screen that saves a change writes to storage in the same tab, which fires no event
		return () => {
			window.removeEventListener('online', up);
			window.removeEventListener('offline', down);
			window.removeEventListener('storage', read);
			clearInterval(timer);
		};
	}

	/** Reads what is kept now, without waiting for the next tick. */
	refresh() {
		this.kept = loadQueue(this.#user);
	}

	/** Tries to send what is kept, in order. Returns how many changes are still kept. */
	async send(): Promise<number> {
		const r = await flush(loadQueue(this.#user), sendChange);
		saveQueue(r.left, this.#user);
		this.kept = r.left;
		this.refused = [...this.refused, ...r.failed];
		return r.left.length;
	}

	/** Deletes what is kept on this device. */
	clear() {
		saveQueue([], this.#user);
		this.kept = [];
	}
}

export const connection = new Connection();
