<script lang="ts">
	import Dialog from '#lib/ui/Dialog.svelte';
	import RateList from '../../parts/RateList.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import type { RoomCard } from '../../cards.ts';
	import { photoSet, photoSrc } from '../../photos.ts';

	let { b, card }: { b: Booking; card: RoomCard } = $props();
	let open = $state(false);
	const photos = $derived(card.type.photos ?? []);
	const texts = $derived(card.type.descriptions ?? {});
	const language = $derived([b.locale, b.info.defaultLocale, 'en', ...Object.keys(texts)].find((l) => texts[l]));
	const guests = $derived(b.t('guest.upTo', { count: card.type.maxGuests }));
	const size = $derived(card.type.sizeM2 > 0 ? b.t('guest.size', { count: card.type.sizeM2 }) : '');
	const facts = $derived(
		[
			['guest.sizeLabel', size],
			['guest.bed', card.type.beds],
			['guest.guests', guests],
			['guest.inRoom', card.type.amenities.join(', ')]
		].filter(([, value]) => value)
	);
	// Offers start open on this theme.
	const openOffers = (node: HTMLElement) => node.querySelectorAll<HTMLDetailsElement>('details[data-part="offers"]').forEach((d) => (d.open = true));
</script>

<li class="room" class:bare={!photos.length} data-part="room">
	<div>
		{#if photos[0]}
			<img class="photo" src={photoSrc(b.slug, photos[0].id, 800)} srcset={photoSet(b.slug, photos[0].id)} sizes="(min-width: 1024px) 520px, 100vw" alt={photos[0].caption} loading="lazy" />
		{/if}
		<div class="words">
			<div class="name">
				<h3>{card.type.name}</h3>
				{#if card.left}<strong class="left">{b.t('guest.left', { count: card.left })}</strong>{/if}
			</div>
			{#if language}
				<p class="muted">{texts[language]}</p>
				{#if card.type.autoDescriptions?.includes(language)}<p class="muted">{b.t('guest.machine')}</p>{/if}
			{/if}
			<ul class="facts">
				{#each [size, card.type.beds, guests, ...card.type.amenities].filter(Boolean) as fact, i (i)}<li>{fact}</li>{/each}
			</ul>
			<button type="button" class="more" data-part="room-open" onclick={() => (open = true)}>{b.t('guest.roomDetails')}</button>
		</div>
	</div>
	<div class="rates" {@attach openOffers}><RateList {b} {card} /></div>
</li>

{#if open}
	<Dialog title={card.type.name} closeLabel={b.t('guest.close')} wide bind:open>
		<div class="detail" data-sheet="room">
			{#each photos as photo (photo.id)}
				<img class="photo" src={photoSrc(b.slug, photo.id, 800)} srcset={photoSet(b.slug, photo.id)} sizes="100vw" alt={photo.caption} loading="lazy" />
			{/each}
			{#if language}<p class="lead">{texts[language]}</p>{/if}
			<dl>
				{#each facts as [key, value] (key)}<div><dt>{b.t(key)}</dt><dd>{value}</dd></div>{/each}
			</dl>
			<h3>{b.t('guest.rates')}</h3>
			<div {@attach openOffers}><RateList {b} {card} /></div>
		</div>
	</Dialog>
{/if}

<style>
	.room {
		overflow: hidden;
		border-radius: 4px;
		background: var(--color-surface);
	}
	.photo {
		display: block;
		inline-size: 100%;
		aspect-ratio: 4 / 3;
		object-fit: cover;
	}
	.words {
		padding: 20px 16px 16px;
	}
	.rates {
		padding: 0 16px 20px;
		border-block-start: 1px solid var(--color-border);
	}
	.name {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 16px;
	}
	.words h3 {
		font: 500 26px / 32px var(--busy-serif);
	}
	.left {
		padding: 3px 10px;
		border: 1px solid var(--color-text);
		border-radius: 4px;
		font: 600 14px / 20px var(--busy-sans);
	}
	p {
		margin-block-start: 8px;
		overflow-wrap: anywhere;
	}
	.facts {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 20px;
		margin: 12px 0 0;
		padding: 0;
		list-style: none;
		font: var(--font-label);
	}
	.more {
		min-block-size: var(--control-height);
		margin-block-start: 8px;
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--color-action-ink);
		font: var(--font-body-strong);
		text-decoration: underline;
		text-underline-offset: 5px;
		cursor: pointer;
	}
	.detail {
		display: flex;
		flex-direction: column;
		gap: 24px;
	}
	.detail .photo {
		aspect-ratio: 1040 / 600;
		max-block-size: 55dvh;
	}
	.lead {
		font: 300 24px / 36px var(--busy-serif);
	}
	dl {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
		gap: 16px 24px;
		margin: 0;
	}
	dl div {
		padding-block-start: 12px;
		border-block-start: 1px solid var(--palette-border-strong);
	}
	dt {
		font: var(--font-label);
		color: var(--color-text-muted);
	}
	dd {
		margin: 2px 0 0;
	}
	@media (min-width: 640px) {
		.room {
			padding: 20px;
		}
		.words {
			padding: 28px 4px 0;
		}
		.photo {
			border-radius: 4px;
		}
		.rates {
			padding: 0;
			border: 0;
		}
		.words h3 {
			font-size: 32px;
			line-height: 40px;
		}
	}
	@media (min-width: 1024px) {
		.room:not(.bare) {
			display: grid;
			grid-template-columns: minmax(0, 1fr) minmax(0, 1.07fr);
			gap: 32px;
			align-items: start;
		}
	}
</style>
