<script lang="ts">
	import type { Snippet } from 'svelte';

	// One labelled block inside a panel. The label is one step above the field labels inside it.
	let { title, children }: { title: string; children: Snippet } = $props();
</script>

<section aria-label={title}>
	<h3>{title}</h3>
	{@render children()}
</section>

<style>
	section {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	h3 {
		margin: 0;
		font: var(--font-body-strong);
		color: var(--color-text);
	}
</style>
