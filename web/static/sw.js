// Keeps the housekeeper's Rooms screen working with no signal (journey H7).
// It caches the app files and the few lists that screen reads. The network is tried first, so a
// connection always wins; the copy is only used when the request fails or takes too long.
// Nothing else under /api is stored, and signing out deletes the stored lists.
const SHELL = 'hotel-shell-v1';
const DATA = 'hotel-data-v1';
const LISTS = ['/api/me', '/api/properties', '/api/rooms', '/api/room-types', '/api/housekeeping/tasks', '/api/housekeeping/holds', '/api/colleagues'];
const SLOW_MS = 4000; // a corridor with one bar of signal: use the copy after 4 seconds

self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', (e) => e.waitUntil(self.clients.claim()));

const wanted = (url) => url.origin === self.location.origin && (url.pathname.startsWith('/api/') ? LISTS.includes(url.pathname) : true);

// The room lists depend on the property the person works in, which travels in a header; their copy is kept per property.
function keyOf(req) {
	const url = new URL(req.url);
	if (url.pathname.startsWith('/api/') && !['/api/me', '/api/properties'].includes(url.pathname)) url.searchParams.set('__p', req.headers.get('X-Property-Id') || '');
	return url.href;
}

async function networkFirst(req, cacheName, fallback) {
	const cache = await caches.open(cacheName);
	const key = keyOf(req);
	const net = fetch(req).then(
		(res) => {
			// a redirect cannot be shown as a page later, so it is not kept
			if (res.ok && !res.redirected) cache.put(key, res.clone());
			return res;
		},
		() => null
	);
	const first = await Promise.race([net, new Promise((r) => setTimeout(() => r(undefined), SLOW_MS))]);
	if (first) return first;
	const copy = (await cache.match(key)) || (fallback && (await cache.match(fallback)));
	if (copy) return copy;
	return (await net) || Response.error();
}

async function forgetLists() {
	const cache = await caches.open(DATA);
	for (const req of await cache.keys()) {
		const path = new URL(req.url).pathname;
		if (LISTS.includes(path) && path !== '/api/me' && path !== '/api/properties') await cache.delete(req);
	}
}

self.addEventListener('fetch', (e) => {
	const req = e.request;
	const url = new URL(req.url);
	if (url.origin !== self.location.origin) return;
	if (req.method !== 'GET') {
		if (url.pathname === '/api/sign-out') e.waitUntil(caches.delete(DATA));
		// After a save the stored lists are out of date: on a slow connection the copy would be shown in place of the list with the change.
		else if (url.pathname.startsWith('/api/')) e.waitUntil(forgetLists());
		return;
	}
	if (!wanted(url)) return;
	const isList = url.pathname.startsWith('/api/');
	e.respondWith(networkFirst(req, isList ? DATA : SHELL, req.mode === 'navigate' ? '/rooms' : undefined));
});

// The page lists the files it has loaded so far, so a first visit is already usable offline.
// The lists are not primed here: the page asks for them again once this worker controls it.
self.addEventListener('message', (e) => {
	if (e.data?.type !== 'prime') return;
	const client = e.source;
	e.waitUntil(
		(async () => {
			const cache = await caches.open(SHELL);
			const urls = e.data.urls.filter((u) => {
				const url = new URL(u);
				return wanted(url) && !url.pathname.startsWith('/api/');
			});
			// a few at a time: a screen is hundreds of small files in development
			for (let i = 0; i < urls.length; i += 8) {
				await Promise.all(
					urls.slice(i, i + 8).map(async (u) => {
						try {
							const res = await fetch(u, { credentials: 'same-origin' });
							if (res.ok && !res.redirected) await cache.put(u, res);
						} catch {
							/* offline already: nothing to prime */
						}
					})
				);
			}
			// the page waits for this before it says the screen works with no signal
			client?.postMessage({ type: 'primed' });
		})()
	);
});
