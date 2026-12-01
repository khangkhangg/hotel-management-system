// A printed hotel folio with a window in it.
import type { GuestTheme } from '../index.ts';
import Details from './Details.svelte';
import Done from './Done.svelte';
import Home from './Home.svelte';

export default {
	name: 'elegant',
	themeColor: '#F5F4F0',
	Home,
	Details,
	Done,
	pairs: [
		['--color-text', '--color-page', 4.5],
		['--color-text', '--color-surface', 4.5],
		['--color-text', '--elegant-powder', 4.5],
		['--color-text-muted', '--color-page', 4.5],
		['--color-text-muted', '--color-surface', 4.5],
		['--color-border-button', '--color-page', 3],
		['--color-border-button', '--color-surface', 3],
		['--color-action-text', '--brand', 4.5],
		['--color-action-ink', '--color-page', 4.5],
		['--color-action-ink', '--color-surface', 4.5]
	]
} satisfies GuestTheme;
