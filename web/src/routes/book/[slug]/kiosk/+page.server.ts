import { error } from '@sveltejs/kit';
import { apiOrigin } from '#lib/server/origin.ts';
import type { PageServerLoad } from './$types';

// The tablet page: the hotel's name, theme and colour, as on its booking page. It is never indexed and never kept
// by the browser's back and forward cache, because the next guest could otherwise see the last one's screen.
export const load: PageServerLoad = async ({ params, fetch, setHeaders }) => {
	setHeaders({ 'cache-control': 'no-store', 'x-robots-tag': 'noindex, nofollow' });
	const res = await fetch(`${apiOrigin()}/api/public/${encodeURIComponent(params.slug)}`);
	if (res.status === 404) error(404, 'We could not find this hotel.');
	if (!res.ok) error(502, 'The tablet is not available right now.');
	return { info: await res.json() };
};
