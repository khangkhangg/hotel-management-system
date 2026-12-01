// Simple: a printed poster, with a yellow sheet, thick black rules, a very big name and big prices.
import type { GuestTheme } from '../index.ts';
import Details from './Details.svelte';
import Done from './Done.svelte';
import Home from './Home.svelte';

export default {
	name: 'simple',
	themeColor: '#FFE27A',
	Home,
	Details,
	Done,
	pairs: [
		['--palette-text', '--palette-surface', 4.5],
		['--palette-text-muted', '--palette-surface', 4.5],
		['--palette-text', '--simple-sun', 4.5],
		['--palette-text-muted', '--simple-sun', 4.5],
		['--palette-surface', '--palette-text', 4.5],
		['--color-action-text', '--brand', 4.5],
		['--color-action-ink', '--palette-surface', 4.5],
		['--simple-edge', '--palette-surface', 3],
		['--palette-border', '--simple-sun', 3]
	]
} satisfies GuestTheme;
