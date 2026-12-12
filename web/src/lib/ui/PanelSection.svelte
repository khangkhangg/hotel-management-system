<script lang="ts">
	import type { Snippet } from 'svelte';

	// One labelled block inside a panel. The label is one step above the field labels inside it.
	let { title, children, action }: { title: string; children: Snippet; action?: Snippet } = $props();
</script>

<section aria-label={title}>
	<div class="head">
		<h3>{title}</h3>
		{@render action?.()}
	</div>
	{@render children()}
</section>

<style>
	section {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
	}
	h3 {
		margin: 0;
		font: var(--font-body-strong);
		color: var(--color-text);
	}
</style>
