<script lang="ts">
	import type { Booking } from '#lib/guest/booking.svelte.ts';
	import GuestFooter from '#lib/guest/GuestFooter.svelte';
	import AboutParts from '#lib/guest/parts/AboutParts.svelte';
	import GuestHeader from '#lib/guest/parts/GuestHeader.svelte';
	import Notices from '#lib/guest/parts/Notices.svelte';
	import RateList from '#lib/guest/parts/RateList.svelte';
	import RoomDetails from '#lib/guest/parts/RoomDetails.svelte';
	import SearchFields from '#lib/guest/parts/SearchFields.svelte';
	import Times from '#lib/guest/parts/about/Times.svelte';
	import Steps from '#lib/guest/parts/Steps.svelte';
	import { photoSet, photoSrc } from '#lib/guest/photos.ts';

	let { b }: { b: Booking } = $props();
	const rating = $derived(b.info.reviews.count > 0 ? `${b.t('guest.reviewRating', { rating: b.info.reviews.average })}, ${b.t('guest.reviewsCount', { count: b.info.reviews.count })}` : '');
</script>

<GuestHeader {b} />
<main id="main" class="page">
	{#if rating || b.info.address}<p class="muted">{[rating, b.info.address].filter(Boolean).join(' · ')}</p>{/if}
	<Steps {b} />
	<SearchFields {b} />
	<Times {b} />
	<Notices {b} />
	{#if !b.searched && (b.busy || !b.arrived) && b.info.ratePlans.length}
		<div class="stack" aria-busy="true">
			<span class="loading">{b.t('guest.loadingRooms')}</span>
			<span class="skeleton" aria-hidden="true"></span>
			<span class="skeleton" aria-hidden="true"></span>
		</div>
	{/if}
	<ul class="plain" data-part="rooms">
		{#each b.cards as card (card.type.id)}
			{@const photo = card.type.photos?.[0]}
			<li class="card" data-part="room">
				{#if photo}<img src={photoSrc(b.slug, photo.id, 800)} srcset={photoSet(b.slug, photo.id)} sizes="(min-width: 640px) 60rem, 100vw" alt={photo.caption} loading="lazy" />{/if}
				<h2>{card.type.name}</h2>
				<p class="muted">{b.t('guest.upTo', { count: card.type.maxGuests })} · {b.t('guest.nights', { count: b.nights })}</p>
				<p class="muted">{[card.type.sizeM2 > 0 ? b.t('guest.size', { count: card.type.sizeM2 }) : '', card.type.beds, ...card.type.amenities].filter(Boolean).join(' · ')}</p>
				{#if card.left}<p><strong>{b.t('guest.left', { count: card.left })}</strong></p>{/if}
				<RoomDetails {b} {card} />
				<RateList {b} {card} />
			</li>
		{/each}
	</ul>
	<AboutParts {b} />
</main>
<GuestFooter legal={b.info.legal} slug={b.slug} t={b.t} />

<style>
	img {
		inline-size: 100%;
		aspect-ratio: 16 / 9;
		object-fit: cover;
		border-radius: var(--radius-md);
	}
	.skeleton {
		display: block;
		/* Tall enough to keep the text below out of the first screen, so it does not move when rooms arrive. */
		block-size: 50vh;
		border-radius: var(--radius-md);
		background: var(--color-surface-muted);
	}
	/* A book control stays in view: on a phone the stay bar follows the scroll. */
	@media (max-width: 639px) {
		.page > :global([data-part='search']) {
			position: sticky;
			inset-block-start: 0;
			z-index: 1;
		}
	}
	.loading {
		position: absolute;
		inline-size: var(--size-hidden);
		block-size: var(--size-hidden);
		overflow: hidden;
		clip-path: inset(50%);
	}
</style>
