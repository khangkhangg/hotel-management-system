<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';
	import PhotoViewer from '../../PhotoViewer.svelte';
	import { photoSet, photoSrc } from '../../photos.ts';

	let { b }: { b: Booking } = $props();
	let viewing = $state<number | null>(null);
	const photos = $derived(b.info.site.photos);
</script>

{#if photos.length}
	<ul aria-label={b.t('guest.photos')}>
		{#each photos as ph, n (ph.id)}
			<li>
				<figure>
					<button type="button" aria-label={b.t('guest.openPhoto', { n: n + 1 })} onclick={() => (viewing = n)}><img src={photoSrc(b.slug, ph.id, 1600)} srcset={photoSet(b.slug, ph.id)} sizes="(min-width: 1024px) 45vw, 100vw" width={ph.width || undefined} height={ph.height || undefined} alt="" loading="lazy" /></button>
					{#if ph.caption}<figcaption class="muted">{ph.caption}</figcaption>{/if}
				</figure>
			</li>
		{/each}
	</ul>
	{#if viewing !== null}<PhotoViewer photos={photos.map((p) => ({ src: photoSrc(b.slug, p.id), caption: p.caption }))} start={viewing} t={b.t} onclose={() => (viewing = null)} />{/if}
{/if}

<style>
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(var(--card-min), 100%), 1fr));
		gap: var(--gap-related);
	}
	figure {
		margin: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}
	button {
		all: unset;
		display: block;
		cursor: pointer;
		border-radius: var(--radius-md);
	}
	button:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--space-1);
	}
	img {
		display: block;
		inline-size: 100%;
		block-size: auto;
		aspect-ratio: 3 / 2;
		object-fit: cover;
		border-radius: var(--radius-md);
	}
</style>
