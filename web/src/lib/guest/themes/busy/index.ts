import type { GuestTheme } from '../index.ts';
import Details from './Details.svelte';
import Done from './Done.svelte';
import Home from './Home.svelte';

export default {
	name: 'busy',
	themeColor: '#07485B',
	Home,
	Details,
	Done,
	pairs: [
		['--palette-text', '--palette-surface', 4.5],
		['--palette-text', '--palette-page', 4.5],
		['--palette-text-muted', '--palette-surface', 4.5],
		['--palette-text-muted', '--palette-page', 4.5],
		['--color-action-ink', '--palette-surface', 4.5],
		['--color-action-ink', '--palette-page', 4.5],
		['--color-action-text', '--brand', 4.5],
		['--palette-text-inverse', '--busy-lagoon', 4.5],
		['--busy-on-lagoon', '--busy-lagoon', 4.5],
		['--busy-lagoon', '--palette-surface', 4.5],
		['--busy-disabled-text', '--busy-disabled', 4.5],
		['--palette-border-strong', '--palette-surface', 3],
		['--palette-border-strong', '--palette-page', 3]
	]
} satisfies GuestTheme;
