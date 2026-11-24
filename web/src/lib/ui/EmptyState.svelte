<script lang="ts">
	import type { Snippet } from 'svelte';

	// What an empty list looks like: what belongs here, what to do next, and the one action.
	let { title, text, action }: { title: string; text?: string; action?: Snippet } = $props();
</script>

<div class="empty">
	<h2>{title}</h2>
	{#if text}<p>{text}</p>{/if}
	{#if action}<div class="action">{@render action()}</div>{/if}
</div>

<style>
	.empty {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--gap-related);
		max-inline-size: var(--form-width);
		padding: var(--space-6);
		border: var(--border-width) dashed var(--color-border-input);
		border-radius: var(--radius-card);
		background: var(--color-surface);
	}
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	p {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-body);
	}
	.action {
		padding-block-start: var(--gap-tight);
	}
</style>
