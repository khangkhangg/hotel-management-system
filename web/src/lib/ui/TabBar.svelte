<script lang="ts">
	import { goto } from '$app/navigation';
	import Segmented from './Segmented.svelte';

	type Tab = { id: string; label: string; href: string };
	let { tabs, value, label }: { tabs: Tab[]; value: string; label: string } = $props();

	let bar: HTMLElement | undefined = $state();
	// The open tab is brought into view, so on a phone it is never hidden past the edge.
	$effect(() => {
		value;
		bar?.querySelector('[aria-pressed="true"]')?.scrollIntoView({ inline: 'center', block: 'nearest' });
	});

	const open = (id: string) => {
		const tab = tabs.find((x) => x.id === id);
		if (tab) goto(tab.href);
	};
</script>

<nav class="tabbar" bind:this={bar} aria-label={label} style="--tabs: {tabs.length}">
	<Segmented options={tabs} {value} onchange={open} />
</nav>

<style>
	/* Many tabs scroll sideways inside this box, so the page itself never does. */
	.tabbar {
		overflow-x: auto;
		max-inline-size: 100%;
	}
	.tabbar :global(.segmented) {
		min-inline-size: calc(var(--tabs) * 6.5rem);
		inline-size: 100%;
	}
</style>
