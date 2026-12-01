import { enqueue, flush, loadQueue, saveQueue, sendChange, type Change } from '../housekeeping/queue.ts';

/** Whether this device has a connection, and the changes it keeps for later, whichever screen made them. */
class Connection {
	online = $state(true);
	kept = $state<Change[]>([]);
	/** Changes the server would not take, until the person has seen the list. */
	refused = $state<Change[]>([]);
	#user = '';
	#sending: Promise<number> | null = null;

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

	/** Keeps a change to send later. */
	keep(c: Change) {
		saveQueue(enqueue(loadQueue(this.#user), c), this.#user);
		this.refresh();
	}

	/** Tries to send what is kept, in order. Returns how many changes are still kept. */
	send(): Promise<number> {
		// 2 callers at once share 1 run, so no change goes twice
		return (this.#sending ??= this.#flush().finally(() => (this.#sending = null)));
	}

	async #flush(): Promise<number> {
		const before = loadQueue(this.#user);
		const r = await flush(before, sendChange);
		const added = loadQueue(this.#user).filter((c) => !before.some((b) => b.id === c.id));
		const left = [...r.left, ...added];
		saveQueue(left, this.#user);
		this.kept = left;
		this.refused = [...this.refused, ...r.failed];
		return left.length;
	}

	/** Deletes what is kept on this device. */
	clear() {
		saveQueue([], this.#user);
		this.kept = [];
	}
}

export const connection = new Connection();
