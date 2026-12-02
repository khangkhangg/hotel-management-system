<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '#lib/api.ts';
	import { shapeOf } from '#lib/guest/logoShape.ts';
	import { photoSrc } from '#lib/guest/photos.ts';

	// The hotel logo for the staff header and printed pages, in a box that keeps its shape.
	let src = $state('');
	let tall = $state(false);
	onMount(async () => {
		try {
			const s = await api.get<{ slug: string; logo: string }>('/api/site');
			if (s.logo) src = photoSrc(s.slug, s.logo, 400);
		} catch {
			// A role that cannot read the site profile just sees the hotel name.
		}
	});
</script>

{#if src}<img class:tall {src} alt="" onload={(e) => (tall = shapeOf(e.currentTarget as HTMLImageElement) === 'tall')} />{/if}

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
	.tall {
		max-block-size: var(--logo-tall-h);
		min-inline-size: var(--logo-max-h);
		box-sizing: border-box;
		padding: var(--space-1);
		background: var(--logo-chip);
		border-radius: var(--radius-sm);
	}
</style>
