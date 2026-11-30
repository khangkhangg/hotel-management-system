<script lang="ts">
	// What a list looks like while it loads: bars in the shape of the rows, so nothing jumps when the data arrives.
	let { rows = 3 }: { rows?: number } = $props();
</script>

<div class="skeleton" aria-busy="true">
	<span class="visually-hidden">Loading</span>
	{#each Array.from({ length: rows }, (_, i) => i) as i (i)}
		<span class="bar" aria-hidden="true"></span>
	{/each}
</div>

<style>
	.skeleton {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.bar {
		display: block;
		block-size: var(--row-height);
		border-radius: var(--radius-control);
		background: var(--color-surface-muted);
		animation: pulse var(--duration-skeleton) var(--ease-standard) infinite alternate;
	}
	@keyframes pulse {
		from {
			opacity: 1;
		}
		to {
			opacity: 0.5;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.bar {
			animation: none;
		}
	}
</style>
