// Slowing down, with water and shade.
import type { GuestTheme } from '../index.ts';
import Details from './Details.svelte';
import Done from './Done.svelte';
import Home from './Home.svelte';

export default {
	name: 'retreat',
	themeColor: '#E4E8DF',
	Home,
	Details,
	Done,
	pairs: [
		['--color-text', '--color-page', 4.5],
		['--color-text', '--color-surface', 4.5],
		['--color-text', '--retreat-water', 4.5],
		['--color-text-muted', '--color-page', 4.5],
		['--color-text-muted', '--color-surface', 4.5],
		['--color-surface', '--color-text', 4.5],
		['--color-border-button', '--color-page', 3],
		['--color-border-button', '--color-surface', 3],
		['--color-action-text', '--brand', 4.5],
		['--color-action-ink', '--color-page', 4.5],
		['--color-action-ink', '--color-surface', 4.5]
	]
} satisfies GuestTheme;
