// Modern: white, navy and apricot. Every main band is split into a photo half and a solid half.
import type { GuestTheme } from '../index.ts';
import Details from './Details.svelte';
import Done from './Done.svelte';
import Home from './Home.svelte';

export default {
	name: 'modern',
	themeColor: '#FFFFFF',
	Home,
	Details,
	Done,
	pairs: [
		['--palette-text', '--palette-surface', 4.5],
		['--palette-text-muted', '--palette-surface', 4.5],
		['--palette-text', '--modern-apricot', 4.5],
		['--palette-text-muted', '--modern-apricot', 4.5],
		['--modern-on-navy', '--modern-navy', 4.5],
		['--color-action-text', '--brand', 4.5],
		['--color-action-ink', '--palette-surface', 4.5],
		['--modern-apricot', '--modern-navy', 4.5],
		['--color-status-warning-fg', '--palette-surface', 4.5],
		['--palette-border-strong', '--palette-surface', 3],
		['--modern-navy', '--modern-apricot', 3]
	]
} satisfies GuestTheme;
