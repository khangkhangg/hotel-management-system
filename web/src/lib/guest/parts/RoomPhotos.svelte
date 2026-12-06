<script lang="ts">
	import type { Booking } from '../booking.svelte.ts';
	import { photoSet, photoSrc } from '../photos.ts';

	// A room's photos in a strip: the guest swipes on a phone and scrolls or tabs on a desktop.
	let { b, photos }: { b: Booking; photos: { id: string; caption?: string; width?: number; height?: number }[] } = $props();
</script>

{#if photos.length}
	<ul class="plain strip" data-part="room-photos" aria-label={b.t('guest.photos')} tabindex="0">
		{#each photos as photo, i (photo.id)}
			<li><img src={photoSrc(b.slug, photo.id, 800)} srcset={photoSet(b.slug, photo.id)} sizes="(min-width: 640px) 60rem, 100vw" alt={photo.caption ?? ''} loading={i === 0 ? 'eager' : 'lazy'} /></li>
		{/each}
	</ul>
{/if}

<style>
	.strip {
		display: flex;
		flex-direction: row;
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		overflow-x: auto;
		scroll-snap-type: x mandatory;
		border-radius: var(--radius-md);
	}
	li {
		flex: 0 0 100%;
		scroll-snap-align: start;
	}
	img {
		display: block;
		inline-size: 100%;
		aspect-ratio: var(--room-photo-ratio);
		max-block-size: 70dvh;
		object-fit: cover;
	}
</style>
