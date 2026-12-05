<script lang="ts">
	import type { Snippet } from 'svelte';

	// Fields in columns on a wide screen, so short inputs stay short. A field that needs the full row puts class="wide" on its wrapper.
	let { children }: { children: Snippet } = $props();
</script>

<div class="grid">{@render children()}</div>

<style>
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(var(--field-min), 1fr));
		align-items: end;
		gap: var(--gap-related);
	}
	/* an error line under one field must not push its neighbour's input out of line */
	.grid:has(:global([aria-invalid='true'])) {
		align-items: start;
	}
	.grid > :global(.wide) {
		grid-column: 1 / -1;
	}
</style>
