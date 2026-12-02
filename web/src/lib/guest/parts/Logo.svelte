<script lang="ts">
	import type { Booking } from '../booking.svelte.ts';
	import { photoSrc } from '../photos.ts';

	// The hotel logo in a box that keeps its shape: a tall, wide or square picture all fit inside it.
	let { b }: { b: Booking } = $props();
</script>

{#if b.info.site.logo}<img class="logo" src={photoSrc(b.slug, b.info.site.logo)} alt="" />{/if}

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
</style>
