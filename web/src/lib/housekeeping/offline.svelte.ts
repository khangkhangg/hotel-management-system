import { api } from '../api.ts';
import { t } from '../i18n.ts';
import { connection } from '../shell/connection.svelte.ts';
import { enqueue, flush, loadQueue, saveQueue, sendChange, type Change } from './queue.ts';

/**
 * What the Rooms screen knows about the connection: whether it is there, which taps are waiting,
 * and what happened the last time they were sent.
 */
class Offline {
	online = $state(true);
	queue = $state<Change[]>([]);
	syncing = $state(false);
	result = $state('');
	#synced: () => void = () => {};
	#user = '';

	/** Starts watching. Returns the function that stops it. */
	start(synced: () => void, user: string) {
		this.#user = user;
		this.#synced = synced;
		this.online = navigator.onLine;
		this.queue = loadQueue(user);
		const up = () => {
			this.online = true;
			void this.sync();
		};
		const down = () => (this.online = false);
		window.addEventListener('online', up);
		window.addEventListener('offline', down);
		// the browser can say "online" before the connection really works, so waiting taps are retried
		const timer = setInterval(() => this.online && void this.sync(), 10_000);
		if (this.online) void this.sync();
		return () => {
			window.removeEventListener('online', up);
			window.removeEventListener('offline', down);
			clearInterval(timer);
		};
	}

	add(c: Change) {
		this.queue = enqueue(this.queue, c);
		saveQueue(this.queue, this.#user);
		this.result = '';
	}

	async sync() {
		if (this.syncing || this.queue.length === 0) return;
		this.syncing = true;
		const total = this.queue.length;
		const r = await flush(this.queue, sendChange);
		this.queue = r.left;
		connection.refused = [...connection.refused, ...r.failed];
		saveQueue(this.queue, this.#user);
		this.syncing = false;
		if (r.left.length === 0) {
			this.result = t('offline.result', { sent: r.sent, total });
			if (r.failed.length) this.result += ' ' + t('offline.failed', { list: r.failed.map((c) => `${t('rooms.room', { number: c.room })}: ${c.label}`).join(', ') });
			this.#synced();
		}
	}

	dismiss() {
		this.result = '';
	}
}

export const offline = new Offline();

/** Installs the service worker that keeps the screen's files and lists, and tells it what is loaded so far. */
export async function registerWorker(): Promise<boolean> {
	if (!('serviceWorker' in navigator)) return false;
	try {
		await navigator.serviceWorker.register('/sw.js');
		const reg = await navigator.serviceWorker.ready;
		// "ready" can come before the worker takes over this page; lists asked for until then never pass through it, so they would not be kept
		if (!navigator.serviceWorker.controller) {
			await new Promise<void>((done) => {
				navigator.serviceWorker.addEventListener('controllerchange', () => done(), { once: true });
				setTimeout(done, 5000);
			});
		}
		// the layout asked for these before the worker was in charge, so they are asked for again to be kept
		await Promise.allSettled([fetch('/api/me'), fetch('/api/properties')]);
		const primed = new Promise<void>((done) => {
			navigator.serviceWorker.addEventListener('message', (e) => e.data?.type === 'primed' && done());
			setTimeout(done, 60_000);
		});
		reg.active?.postMessage({ type: 'prime', urls: [location.href, ...performance.getEntriesByType('resource').map((e) => e.name)] });
		await primed;
		return true;
	} catch {
		return false; // no worker: the screen works online as before
	}
}
