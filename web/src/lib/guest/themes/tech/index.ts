import type { GuestTheme } from '../index.ts';
import Details from './Details.svelte';
import Done from './Done.svelte';
import Home from './Home.svelte';

const grounds = ['--palette-page', '--palette-surface', '--palette-surface-muted', '--tech-band'];
const status = ['success', 'warning', 'danger', 'info'];

export default {
	name: 'tech',
	themeColor: '#070A12',
	Home,
	Details,
	Done,
	pairs: [
		...grounds.flatMap((ground): [string, string, number][] => [
			['--palette-text', ground, 4.5],
			['--palette-text-subtle', ground, 4.5],
			['--palette-text-muted', ground, 4.5],
			['--color-action-ink', ground, 4.5],
			['--palette-border-strong', ground, 3],
			['--color-focus', ground, 3]
		]),
		...status.map((s): [string, string, number] => [`--palette-${s}-fg`, `--palette-${s}-bg`, 4.5]),
		['--color-action-text', '--color-action', 4.5],
		['--color-action-text', '--color-action-hover', 4.5],
		['--palette-text', '--color-action-wash', 4.5],
		['--color-disabled-text', '--color-disabled-bg', 4.5],
		['--palette-text-inverse', '--brand', 4.5]
	]
} satisfies GuestTheme;
