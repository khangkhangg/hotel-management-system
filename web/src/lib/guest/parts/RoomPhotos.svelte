<script lang="ts">
	import type { Booking } from '../booking.svelte.ts';
	import { photoSet, photoSrc } from '../photos.ts';
	import Button from '#lib/ui/Button.svelte';

	// A room's photos in a strip: the guest swipes on a phone and scrolls or tabs on a desktop.
	let { b, photos, arrows = true }: { b: Booking; photos: { id: string; caption?: string; width?: number; height?: number }[]; arrows?: boolean } = $props();
	let strip = $state<HTMLElement>();
	// A mouse cannot swipe, and the strip shows no scrollbar.
	const turn = (by: number) => strip?.scrollBy({ left: by * strip.clientWidth * (b.dir === 'rtl' ? -1 : 1), behavior: 'smooth' });
</script>

{#if photos.length}
	<div class="photos" data-part="room-photos">
	<ul bind:this={strip} class="plain strip" aria-label={b.t('guest.photos')} tabindex="0">
		{#each photos as photo, i (photo.id)}
			<li><img src={photoSrc(b.slug, photo.id, 800)} srcset={photoSet(b.slug, photo.id)} sizes="(min-width: 640px) 60rem, 100vw" alt={photo.caption ?? ''} loading={i === 0 ? 'eager' : 'lazy'} /></li>
		{/each}
	</ul>
	{#if arrows && photos.length > 1}
		<div class="turn">
			<Button variant="secondary" icon="left" iconOnly onclick={() => turn(-1)}>{b.t('guest.previous')}</Button>
			<Button variant="secondary" icon="right" iconOnly onclick={() => turn(1)}>{b.t('guest.nextPhoto')}</Button>
		</div>
	{/if}
	</div>
{/if}

<style>
	.photos {
		position: relative;
		min-inline-size: 0;
	}
	.turn {
		position: absolute;
		inset-block-start: 50%;
		inset-inline: var(--space-2);
		translate: 0 -50%;
		display: flex;
		justify-content: space-between;
		pointer-events: none;
	}
	.turn :global(.button) {
		pointer-events: auto;
		background: var(--color-surface);
	}
	.turn:dir(rtl) :global(.icon) {
		scale: -1 1;
	}
	@media (hover: none) {
		.turn {
			display: none;
		}
	}
	.strip {
		display: flex;
		flex-direction: row;
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		overflow-x: auto;
		scrollbar-width: none;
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
