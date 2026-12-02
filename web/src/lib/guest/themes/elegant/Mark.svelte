<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';
	import { photoSrc } from '../../photos.ts';

	let { b }: { b: Booking } = $props();
</script>

{#if b.info.site.logo}
	<img class="mark" src={photoSrc(b.slug, b.info.site.logo)} alt="" />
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
</style>
