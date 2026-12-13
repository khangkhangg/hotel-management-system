<script lang="ts">
	import Dialog from '#lib/ui/Dialog.svelte';
	import RateList from '../../parts/RateList.svelte';
	import RoomFacts from '../../parts/RoomFacts.svelte';
	import RoomPhotos from '../../parts/RoomPhotos.svelte';
	import PhotoViewer from '../../PhotoViewer.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import type { RoomCard } from '../../cards.ts';
	import { photoSet, photoSrc } from '../../photos.ts';

	let { b, card }: { b: Booking; card: RoomCard } = $props();
	let open = $state(false);
	let viewing = $state<number | null>(null);
	const photos = $derived(card.type.photos ?? []);
	const texts = $derived(card.type.descriptions ?? {});
	const language = $derived([b.locale, b.info.defaultLocale, 'en', ...Object.keys(texts)].find((l) => texts[l]));
	const guests = $derived(b.t('guest.upTo', { count: card.type.maxGuests }));
	const size = $derived(card.type.sizeM2 > 0 ? b.t('guest.size', { count: card.type.sizeM2 }) : '');
	const facts = $derived(
		[
			['guest.sizeLabel', size],
			['guest.bed', b.bedText(card.type.beds)],
			['guest.guests', guests],
			['guest.inRoom', card.type.amenities.map(b.amenity).join(b.t('guest.comma'))]
		].filter(([, value]) => value)
	);
	const soldOut = $derived(card.plans.length > 0 && card.plans.every(({ quote }) => quote.soldOut));

	// Offers start open on this theme.
	const openOffers = (node: HTMLElement) => node.querySelectorAll<HTMLDetailsElement>('details[data-part="offers"]').forEach((d) => (d.open = true));
</script>

<li class="room" class:soldout={soldOut} data-part="room">
	<div class="row">
		{#if photos.length}
			<button type="button" class="thumb" aria-label={b.t('guest.openPhoto', { n: 1 })} onclick={() => (viewing = 0)}>
				<RoomPhotos {b} {photos} arrows={false} />
			</button>
		{:else}
			<span class="thumb-empty" aria-hidden="true">
				<svg viewBox="0 0 24 24" width="32" height="32" fill="none" stroke="currentColor" stroke-width="1.6"><path d="M3 18v-6a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v6M3 18h18M3 21v-3m18 3v-3M7 10V7h10v3" /></svg>
			</span>
		{/if}
		<div class="words">
			<h3 dir="auto">{card.type.name}</h3>
			{#if card.left}<strong class="left">{b.t('guest.left', { count: card.left })}</strong>{/if}
			<RoomFacts {b} type={card.type} />
			<div class="foot">
				{#if card.from !== null}<p class="from">{b.t('guest.roomsFrom', { amount: b.money(card.from) })}</p>{/if}
				<button type="button" class="more" data-part="room-open" onclick={() => (open = true)}>{b.t('guest.roomDetails')}</button>
			</div>
		</div>
	</div>
	<div class="rates" {@attach openOffers}><RateList {b} {card} /></div>
</li>

{#if viewing !== null}
	<PhotoViewer photos={photos.map((p) => ({ src: photoSrc(b.slug, p.id), caption: p.caption }))} start={viewing} t={b.t} onclose={() => (viewing = null)} />
{/if}

{#if open}
	<Dialog title={card.type.name} closeLabel={b.t('guest.close')} bind:open>
		<div class="detail" data-sheet="room">
			{#each photos as photo (photo.id)}
				<img class="photo" src={photoSrc(b.slug, photo.id, 800)} srcset={photoSet(b.slug, photo.id)} sizes="100vw" alt={photo.caption} loading="lazy" />
			{/each}
			{#if language}<p class="lead" dir="auto">{texts[language]}</p>{#if card.type.autoDescriptions?.includes(language)}<p class="muted">{b.t('guest.machine')}</p>{/if}{/if}
			<dl>
				{#each facts as [key, value] (key)}<div><dt>{b.t(key)}</dt><dd>{value}</dd></div>{/each}
			</dl>
			<h3>{b.t('guest.rates')}</h3>
			<div {@attach openOffers}><RateList {b} {card} /></div>
		</div>
	</Dialog>
{/if}

<style>
	/* A row of 136 at 390: thumb 96, name, 2 facts, price. The rates follow open under it. */
	.room {
		overflow: hidden;
		border-radius: 4px;
		background: var(--color-surface);
	}
	.row {
		display: grid;
		grid-template-columns: 96px minmax(0, 1fr);
		gap: 12px;
		padding: 16px;
		align-items: start;
	}
	.thumb,
	.thumb-empty {
		display: block;
		inline-size: 96px;
		block-size: 96px;
		padding: 0;
		border: 0;
		border-radius: 4px;
		overflow: hidden;
		background: var(--busy-lagoon-tint, var(--palette-surface-muted));
		cursor: pointer;
	}
	.thumb-empty {
		display: grid;
		place-items: center;
		color: var(--busy-lagoon);
		cursor: default;
	}
	/* The strip keeps every photo in the DOM, clipped so only the first shows. */
	.row .thumb :global(.strip) {
		overflow: hidden;
		gap: 0;
		border-radius: 0;
	}
	.row .thumb :global(li) {
		flex: 0 0 96px;
	}
	.row .thumb :global(img) {
		inline-size: 96px;
		block-size: 96px;
		aspect-ratio: 1;
		max-block-size: none;
	}
	.words {
		display: flex;
		flex-direction: column;
		gap: 4px;
		min-inline-size: 0;
	}
	h3 {
		margin: 0;
		font: 600 16px / 22px var(--busy-sans);
		overflow-wrap: anywhere;
	}
	.left {
		color: var(--color-status-warning-fg);
		font: var(--font-label);
	}
	.words :global(.facts li:nth-child(n + 3)) {
		display: none;
	}
	.from {
		margin: 0;
		font: var(--font-label);
		color: var(--color-text-muted);
	}
	.foot {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		column-gap: 16px;
	}
	.more {
		min-block-size: 44px;
		margin: 0;
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--color-action-ink);
		font: var(--font-body-strong);
		text-decoration: underline;
		text-underline-offset: 5px;
		cursor: pointer;
	}
	.soldout .words {
		color: var(--busy-disabled-text);
	}
	.soldout .thumb,
	.soldout .thumb-empty {
		opacity: 0.5;
	}
	.rates {
		padding: 0 16px 20px;
		border-block-start: 1px solid var(--color-border);
	}
	.detail {
		display: flex;
		flex-direction: column;
		gap: 24px;
	}
	.photo {
		display: block;
		inline-size: 100%;
		aspect-ratio: 4 / 3;
		object-fit: cover;
		border-radius: 4px;
	}
	.lead {
		margin: 0;
		font: 600 24px / 32px var(--busy-sans);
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
	h3 + div {
		margin: 0;
	}
	@media (min-width: 744px) {
		.row {
			grid-template-columns: 220px minmax(0, 1fr);
			gap: 24px;
		}
		.thumb,
		.thumb-empty {
			inline-size: 220px;
			block-size: 165px;
		}
		.row .thumb :global(li) {
			flex-basis: 220px;
		}
		.row .thumb :global(img) {
			inline-size: 220px;
			block-size: 165px;
			aspect-ratio: 4 / 3;
		}
		.rates {
			padding-inline: 24px;
		}
	}
	@media (min-width: 1024px) {
		.row {
			grid-template-columns: 200px minmax(0, 1fr);
		}
		.thumb,
		.thumb-empty {
			inline-size: 200px;
			block-size: 150px;
		}
		.row .thumb :global(li) {
			flex-basis: 200px;
		}
		.row .thumb :global(img) {
			inline-size: 200px;
			block-size: 150px;
		}
	}
</style>
