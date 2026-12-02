<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';
	import { shapeOf } from '../../logoShape.ts';
	import { photoSrc } from '../../photos.ts';

	let { b }: { b: Booking } = $props();
	let tall = $state(false);
</script>

{#if b.info.site.logo}
	<img class="mark" class:tall src={photoSrc(b.slug, b.info.site.logo)} alt={b.t('guest.logoAlt', { name: b.info.name })} onload={(e) => (tall = shapeOf(e.currentTarget as HTMLImageElement) === 'tall')} />
{:else}
	<span class="mark" aria-hidden="true">{[...b.info.name][0]}</span>
{/if}

<style>
	.mark {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		box-sizing: border-box;
		inline-size: auto;
		min-inline-size: 48px;
		max-inline-size: min(var(--logo-max-w), 30vw);
		block-size: 48px;
		object-fit: contain;
		border: 1px solid currentColor;
		font-family: var(--elegant-display);
		font-size: 24px;
		line-height: 1;
	}
	.tall {
		padding: var(--space-1);
		background: var(--logo-chip);
	}
</style>
