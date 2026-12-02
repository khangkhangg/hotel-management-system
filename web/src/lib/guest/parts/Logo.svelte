<script lang="ts">
	import type { Booking } from '../booking.svelte.ts';
	import { shapeOf } from '../logoShape.ts';
	import { photoSrc } from '../photos.ts';

	// The hotel logo in a box that keeps its shape: a tall, wide or square picture all fit inside it.
	let { b }: { b: Booking } = $props();
	let tall = $state(false);
</script>

{#if b.info.site.logo}<img class="logo" class:tall src={photoSrc(b.slug, b.info.site.logo)} alt="" onload={(e) => (tall = shapeOf(e.currentTarget as HTMLImageElement) === 'tall')} />{/if}

<style>
	.logo {
		flex: none;
		display: block;
		inline-size: auto;
		block-size: auto;
		max-block-size: var(--logo-max-h);
		max-inline-size: min(var(--logo-max-w), 30vw);
		object-fit: contain;
	}
	/* A tall logo would be a sliver, so it gets a taller box and a neutral chip. */
	.tall {
		max-block-size: var(--logo-tall-h);
		min-inline-size: var(--logo-max-h);
		box-sizing: border-box;
		padding: var(--space-1);
		background: var(--logo-chip);
		border-radius: var(--radius-sm);
	}
</style>
