import type { Handle } from '@sveltejs/kit/hooks';
import { guestLook } from '#lib/server/guestLook.ts';
import { securityHeaders } from '#lib/server/securityHeaders.ts';
import { deniedStatus } from '#lib/server/denied.ts';

export const handle: Handle = async ({ event, resolve }) => {
	const look = await guestLook(event.url, event.fetch, event.request.headers.get('accept-language') ?? '');
	event.locals.guestLang = look.lang;
	const res = await resolve(event, { transformPageChunk: ({ html }) => html.replace('%guest.attrs%', look.attrs).replace('%guest.themeColor%', look.themeColor).replace('%guest.lang%', look.lang).replace('%guest.dir%', look.dir) });
	for (const [k, v] of Object.entries(securityHeaders(event.url.pathname))) res.headers.set(k, v);
	// The staff app has no server render, so the catch-all route is the only way to know an address is not a screen.
	if (event.route.id === '/(app)/[...rest]' && res.status === 200) return new Response(res.body, { status: 404, headers: res.headers });
	// A screen the signed-in role may not open still draws the who-to-ask page, with the right status.
	if (event.route.id?.startsWith('/(app)') && event.request.method === 'GET' && res.status === 200) {
		const status = await deniedStatus(event.url, event.fetch, event.request.headers.get('cookie') ?? '');
		if (status !== 200) return new Response(res.body, { status, headers: res.headers });
	}
	return res;
};
