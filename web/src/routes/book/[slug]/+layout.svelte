<script lang="ts">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import { themeNames } from '#lib/guest/themes/names.ts';
	import '#lib/guest/themes/fonts-scripts.css';
	import '#lib/guest/parts/parts.css';

	// Every theme's tokens, each scoped to :root[data-theme='<name>'].
	import.meta.glob('#lib/guest/themes/*/theme.css', { eager: true });

	let { children }: { children: Snippet } = $props();

	// The server set these before the page rendered. This keeps them on client navigation, and removes them on leaving.
	$effect(() => {
		const root = document.documentElement;
		const site = (page.data as { info?: { site?: { color?: string; theme?: string } } } | undefined)?.info?.site;
		if (!site) return;
		const asked = page.url.searchParams.get('preview') === '1' ? page.url.searchParams.get('theme') : null;
		root.dataset.theme = [asked, site.theme].find((n) => themeNames.some((t) => t === n)) ?? 'classic';
		root.setAttribute('data-brand-scope', '');
		if (site.color) root.style.setProperty('--brand', site.color);
	});
	$effect(() => () => {
		const root = document.documentElement;
		root.removeAttribute('data-theme');
		root.removeAttribute('data-brand-scope');
		root.style.removeProperty('--brand');
	});
</script>

{@render children()}
