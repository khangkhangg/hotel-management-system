import { redirect } from '@sveltejs/kit';

/** An old address that now lives elsewhere. The query (such as ?reservation=) goes with it; a load cannot read the hash. */
export const moved =
	(to: string) =>
	({ url }: { url: URL }) =>
		redirect(307, to + url.search);
