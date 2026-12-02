import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

// Runs static/sw.js against a small stand-in for the worker's global scope.
function worker() {
	const listeners: Record<string, (e: unknown) => void> = {};
	const stores = new Map<string, Map<string, string>>();
	const open = async (name: string) => {
		const store = stores.get(name) ?? stores.set(name, new Map()).get(name)!;
		return { put: async (k: string, v: string) => void store.set(k, v), match: async (k: string) => store.get(k), keys: async () => [...store.keys()].map((url) => ({ url })), delete: async (k: { url: string }) => store.delete(k.url) };
	};
	const self = { location: { origin: 'http://h' }, addEventListener: (n: string, f: (e: unknown) => void) => (listeners[n] = f), skipWaiting() {}, clients: { claim() {} } };
	const caches = { open, delete: async (n: string) => stores.delete(n) };
	new Function('self', 'caches', 'fetch', readFileSync('static/sw.js', 'utf8'))(self, caches, async () => new Response('x'));
	const send = async (method: string, path: string) => {
		const waits: Promise<unknown>[] = [];
		listeners.fetch({ request: { method, url: `http://h${path}`, headers: new Headers(), mode: 'cors' }, waitUntil: (p: Promise<unknown>) => waits.push(p), respondWith() {} });
		await Promise.all(waits);
	};
	return { stores, send, open };
}

test('a save forgets the stored lists, so a slow connection cannot show the list as it was before the save', async () => {
	const w = worker();
	const data = await w.open('hotel-data-v1');
	await data.put('http://h/api/room-types?__p=p1', 'old');
	await data.put('http://h/api/me', 'me');
	await w.send('POST', '/api/room-types');
	expect(w.stores.get('hotel-data-v1')!.has('http://h/api/room-types?__p=p1')).toBe(false);
	expect(w.stores.get('hotel-data-v1')!.has('http://h/api/me')).toBe(true);
});
