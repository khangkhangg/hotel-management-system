<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';
	import { shapeOf } from '../../logoShape.ts';
	import { photoSrc } from '../../photos.ts';

	// The only place the hotel colour appears on this theme.
	let { b }: { b: Booking } = $props();
	let tall = $state(false);
</script>

<span class="mark" class:hotel-chip={!!b.info.site.logo} aria-hidden="true">
	{#if b.info.site.logo}<img class:tall src={photoSrc(b.slug, b.info.site.logo)} alt={b.t('guest.logoAlt', { name: b.info.name })} onload={(e) => (tall = shapeOf(e.currentTarget as HTMLImageElement) === 'tall')} />{:else}{Array.from(b.info.name)[0]}{/if}
</span>

<style>
	.mark {
		flex: none;
		display: flex;
		align-items: center;
		justify-content: center;
		min-inline-size: 36px;
		max-inline-size: min(var(--logo-max-w), 30vw);
		block-size: 36px;
		overflow: hidden;
		border-radius: 10px;
		background: var(--brand);
		box-shadow: inset 0 0 0 1px rgb(255 255 255 / 0.28);
		color: var(--palette-text-inverse);
		font: 500 16px / 1 var(--tech-sans);
	}
	img {
		block-size: 100%;
		inline-size: auto;
		max-inline-size: 100%;
		padding: 4px;
		box-sizing: border-box;
		object-fit: contain;
	}
	.tall {
		min-inline-size: 36px;
		background: var(--logo-chip);
	}
	/* A hotel logo image sits on a light chip, 40 high with 4 px of padding. */
	.hotel-chip {
		block-size: 40px;
		background: var(--palette-text-inverse);
	}
</style>
