<script lang="ts">
	import { onMount, type Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';

	// A section that is closed on a phone and open from 640 px. The heading stays in the summary and the content stays in the page.
	let { title, children }: { title: string; children: Snippet } = $props();
	let open = $state(false);
	onMount(() => {
		open = typeof matchMedia === 'function' && matchMedia('(min-width: 640px)').matches;
	});
</script>

<details class="fold" bind:open>
	<summary><h2>{title}</h2><Icon name="down" /></summary>
	{@render children()}
</details>

<style>
	summary {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-4);
		min-block-size: var(--control-height);
		cursor: pointer;
		list-style: none;
	}
	summary::-webkit-details-marker {
		display: none;
	}
	h2 {
		margin: 0;
		font: var(--bottom-heading);
	}
	details[open] > summary :global(.icon) {
		rotate: 180deg;
	}
	details[open] > summary {
		margin-block-end: var(--space-4);
	}
</style>
