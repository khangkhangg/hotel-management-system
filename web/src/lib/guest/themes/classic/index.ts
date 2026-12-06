// Classic keeps the app's look. Its colours are the tokens of tokens.css with the hotel's --brand.
import type { GuestTheme } from '../index.ts';
import Details from './Details.svelte';
import Done from './Done.svelte';
import Home from './Home.svelte';

export default {
	name: 'classic',
	themeColor: null,
	Home,
	Details,
	Done,
	pairs: [
		['--palette-text', '--palette-surface', 4.5],
		['--palette-text', '--palette-page', 4.5],
		['--palette-text-muted', '--palette-surface', 4.5],
		['--palette-text-muted', '--palette-page', 4.5],
		['--color-action-text', '--brand', 4.5],
		['--color-action-ink', '--palette-surface', 4.5],
		['--palette-text', '--classic-paper', 4.5],
		['--palette-text-muted', '--classic-paper', 4.5],
		['--color-status-warning-fg', '--palette-surface', 4.5]
	]
} satisfies GuestTheme;
