import type { Handle } from '@sveltejs/kit/hooks';
import { guestLook } from '#lib/server/guestLook.ts';

export const handle: Handle = async ({ event, resolve }) => {
	const look = await guestLook(event.url, event.fetch, event.request.headers.get('accept-language') ?? '');
	const res = await resolve(event, { transformPageChunk: ({ html }) => html.replace('%guest.attrs%', look.attrs).replace('%guest.themeColor%', look.themeColor).replace('%guest.lang%', look.lang).replace('%guest.dir%', look.dir) });
	// The staff app has no server render, so the catch-all route is the only way to know an address is not a screen.
	return event.route.id === '/(app)/[...rest]' && res.status === 200 ? new Response(res.body, { status: 404, headers: res.headers }) : res;
};
