<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';
	import { photoSrc } from '../../photos.ts';

	// The only place the hotel colour appears on this theme.
	let { b }: { b: Booking } = $props();
</script>

<span class="mark" aria-hidden="true">
	{#if b.info.site.logo}<img src={photoSrc(b.slug, b.info.site.logo)} alt="" />{:else}{Array.from(b.info.name)[0]}{/if}
</span>

<style>
	.mark {
		flex: none;
		display: flex;
		align-items: center;
		justify-content: center;
		inline-size: 36px;
		block-size: 36px;
		overflow: hidden;
		border-radius: 10px;
		background: var(--brand);
		box-shadow: inset 0 0 0 1px rgb(255 255 255 / 0.28);
		color: var(--palette-text-inverse);
		font: 500 16px / 1 var(--tech-sans);
	}
	img {
		max-inline-size: 80%;
		max-block-size: 80%;
	}
</style>
