<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '#lib/api.ts';

	let { id, label, path = 'maintenance-tickets' }: { id: string; label: string; path?: string } = $props();
	let src = $state('');

	// The photo needs the property header, so it is fetched as a file and shown from the browser's copy.
	onMount(() => {
		let url = '';
		api.get<Blob>(`/api/${path}/${id}/photo`).then(
			(b) => (src = url = URL.createObjectURL(b)),
			() => {}
		);
		return () => url && URL.revokeObjectURL(url);
	});
</script>

{#if src}<img {src} alt={label} />{/if}

<style>
	img {
		display: block;
		block-size: calc(var(--space-8) * 2);
		max-inline-size: calc(var(--space-8) * 4);
		object-fit: cover;
		border-radius: var(--radius-control);
		border: var(--border-width) solid var(--color-border);
	}
</style>
