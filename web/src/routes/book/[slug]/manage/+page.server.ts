import { error } from '@sveltejs/kit';
import { apiOrigin } from '#lib/server/origin.ts';
import type { PageServerLoad } from './$types';

// The manage page wears the hotel's own header, so it needs the same hotel details the booking page loads.
export const load: PageServerLoad = async ({ params, fetch }) => {
	const res = await fetch(`${apiOrigin()}/api/public/${encodeURIComponent(params.slug)}`);
	if (res.status === 404) error(404, 'We could not find this hotel.');
	if (!res.ok) error(502, 'The booking page is not available right now.');
	return { info: await res.json() };
};
