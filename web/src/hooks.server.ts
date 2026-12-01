import type { Handle } from '@sveltejs/kit/hooks';
import { guestLook } from '#lib/server/guestLook.ts';

export const handle: Handle = async ({ event, resolve }) => {
	const look = await guestLook(event.url, event.fetch);
	return resolve(event, { transformPageChunk: ({ html }) => html.replace('%guest.attrs%', look.attrs).replace('%guest.themeColor%', look.themeColor) });
};
