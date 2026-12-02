<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';
	import { photoSrc } from '../../photos.ts';

	let { b, size = 56 }: { b: Booking; size?: number } = $props();
</script>

<span class="crest" style:--size="{size}px" aria-hidden="true">
	<span>{#if b.info.site.logo}<img src={photoSrc(b.slug, b.info.site.logo)} alt="" />{:else}{Array.from(b.info.name)[0]}{/if}</span>
</span>

<style>
	.crest,
	.crest > span {
		display: flex;
		align-items: center;
		justify-content: center;
		box-sizing: border-box;
		border: 1px solid currentcolor;
		border-radius: var(--size) var(--size) 4px 4px;
	}
	.crest {
		inline-size: var(--size);
		block-size: calc(var(--size) * 1.25);
		padding: 3px;
	}
	.crest > span {
		inline-size: 100%;
		block-size: 100%;
		overflow: hidden;
		padding-block-start: 4px;
		font: 300 calc(var(--size) * 0.55) / 1 var(--busy-serif);
	}
	img {
		max-inline-size: 80%;
		max-block-size: 80%;
		object-fit: contain;
	}
</style>
