<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = { padded?: boolean; label?: string; children: Snippet; actions?: Snippet };
	let { padded = true, label, children, actions }: Props = $props();
</script>

<section class="card" class:padded aria-label={label}>{@render children()}{#if actions}<footer>{@render actions()}</footer>{/if}</section>

<style>
	.card {
		box-sizing: border-box;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		color: var(--color-text);
	}
	/* A card inside a card is flush, so there is one border level. */
	.card :global(.card) {
		padding: 0;
		border: 0;
		border-radius: 0;
		background: transparent;
	}

	/* One filled button, the next step. The others stay quiet. */
	footer {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
		margin-block-start: var(--gap-group);
	}

	footer :global(.secondary) {
		border-color: transparent;
		background: transparent;
	}

	.padded {
		padding: var(--pad-card);
	}
</style>
