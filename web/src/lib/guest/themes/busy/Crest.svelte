<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';
	import { shapeOf } from '../../logoShape.ts';
	import { photoSrc } from '../../photos.ts';

	let { b, size = 56 }: { b: Booking; size?: number } = $props();
	let shape = $state('square');
</script>

<span class="crest" class:wide={shape === 'wide'} style:--size="{size}px" aria-hidden="true">
	<span>{#if b.info.site.logo}<img class:tall={shape === 'tall'} src={photoSrc(b.slug, b.info.site.logo)} alt="" onload={(e) => (shape = shapeOf(e.currentTarget as HTMLImageElement))} />{:else}{Array.from(b.info.name)[0]}{/if}</span>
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
	img.tall {
		box-sizing: border-box;
		padding: 2px;
		background: var(--logo-chip);
	}
	/* A wide logo would shrink to a line inside the arch, so the crest stretches to hold it. */
	.crest.wide {
		inline-size: auto;
		block-size: auto;
		min-inline-size: var(--size);
		border-radius: 14px 14px 4px 4px;
	}
	.crest.wide > span {
		inline-size: auto;
		block-size: auto;
		padding: 6px 10px;
		border-radius: 12px 12px 3px 3px;
	}
	.crest.wide img {
		max-inline-size: min(var(--logo-max-w), 40vw);
		max-block-size: var(--logo-max-h);
	}
</style>
