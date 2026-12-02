<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '#lib/api.ts';
	import { photoSrc } from '#lib/guest/photos.ts';

	// The hotel logo for the staff header and printed pages, in a box that keeps its shape.
	let src = $state('');
	onMount(async () => {
		try {
			const s = await api.get<{ slug: string; logo: string }>('/api/site');
			if (s.logo) src = photoSrc(s.slug, s.logo, 400);
		} catch {
			// A role that cannot read the site profile just sees the hotel name.
		}
	});
</script>

{#if src}<img {src} alt="" />{/if}

<style>
	img {
		flex: none;
		display: block;
		inline-size: auto;
		block-size: auto;
		max-block-size: var(--logo-max-h);
		max-inline-size: min(var(--logo-max-w), 30vw);
		object-fit: contain;
	}
</style>
