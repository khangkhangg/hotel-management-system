import { redirect } from '@sveltejs/kit';

// The old suggestions view is now the Suggestions tab; other queries go with the grid.
export const load = ({ url }: { url: URL }) =>
	redirect(307, url.searchParams.get('view') === 'suggestions' ? '/prices/suggestions' : '/prices/rates' + url.search);
