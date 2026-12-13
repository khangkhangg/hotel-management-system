<script lang="ts">
	import type { Booking } from '#lib/guest/booking.svelte.ts';
	import GuestFooter from '#lib/guest/GuestFooter.svelte';
	import { photoSet, photoSrc } from '#lib/guest/photos.ts';
	import AboutBottom from '#lib/guest/parts/about/AboutBottom.svelte';
	import DateSheet from '#lib/guest/parts/DateSheet.svelte';
	import GuestHeader from '#lib/guest/parts/GuestHeader.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Notices from '#lib/guest/parts/Notices.svelte';
	import RateList from '#lib/guest/parts/RateList.svelte';
	import RoomDetails from '#lib/guest/parts/RoomDetails.svelte';
	import RoomFacts from '#lib/guest/parts/RoomFacts.svelte';
	import RoomPhotos from '#lib/guest/parts/RoomPhotos.svelte';
	import Steps from '#lib/guest/parts/Steps.svelte';
	import Times from '#lib/guest/parts/about/Times.svelte';
	import Stepper from '#lib/guest/parts/Stepper.svelte';

	let { b }: { b: Booking } = $props();
	let picking = $state(false);
	const photos = $derived(b.info.site.photos);
	const cover = $derived(photos.find((p) => p.cover) ?? photos[0]);
	const tagline = $derived(b.siteText('tagline'));
	const description = $derived(b.siteText('description'));
	const reviews = $derived(b.info.reviews);
	const day = (iso: string) => (iso ? new Intl.DateTimeFormat(b.locale, { weekday: 'short', month: 'short', day: 'numeric', timeZone: 'UTC' }).format(new Date(`${iso}T00:00:00Z`)) : '');
</script>

<GuestHeader {b} />
{#if cover}
	<section class="hero" aria-label={b.info.name}><img src={photoSrc(b.slug, cover.id, 800)} srcset={photoSet(b.slug, cover.id)} sizes="100vw" alt={cover.caption} fetchpriority="high" /></section>
{/if}
<main id="main" class="page">
	<section class="band" data-part="name-band" aria-label={b.t('guest.theHotel')}>
		<p class="name" dir="auto">{b.info.name}</p>
		<hr class="rule" />
		{#if b.info.address}<p class="muted" dir="auto">{b.info.address}</p>{/if}
		{#if tagline}<p class="tagline" dir="auto">{tagline}</p>{/if}
	</section>
	{#if description}<p class="welcome" dir="auto">{description}</p>{/if}
		{#if b.note('description')}<p class="muted">{b.note('description')}</p>{/if}
	<Steps {b} />
	<div class="cols">
	<section class="card dates" data-part="search">
			{#if b.seller}<p><strong>{b.t('guest.sellerPrice', { name: b.info.sellerName })}</strong> <span class="muted">{b.t('guest.sellerNote')}</span></p>{/if}
		<button type="button" onclick={() => (picking = true)}><span class="label">{b.t('guest.arrive')}</span><strong><bdi>{day(b.from)}</bdi></strong></button>
		<button type="button" onclick={() => (picking = true)}><span class="label">{b.t('guest.leave')}</span><strong><bdi>{day(b.to)}</bdi></strong></button>
		<button type="button" class="change" onclick={() => (picking = true)}>{b.t('guest.change')}</button>
		<div class="guests"><Stepper {b} label={b.t('guest.adults')} min={1} max={16} bind:value={b.adults} /></div>
	</section>
	<DateSheet {b} bind:open={picking} onsearch={() => b.search()} />
	<Times {b} />
	<Notices {b} />
	{#if !b.searched && (b.busy || !b.arrived) && b.info.ratePlans.length}
		<div class="stack" aria-busy="true"><span class="loading">{b.t('guest.loadingRooms')}</span><span class="skeleton" aria-hidden="true"></span><span class="skeleton" aria-hidden="true"></span></div>
	{/if}
	<h2 class="heading">{b.t('guest.rooms')}</h2>
	<ul id="rooms" class="plain" data-part="rooms">
		{#each b.cards as card (card.type.id)}
			<li class="plate" data-part="room">
				<RoomPhotos {b} photos={card.type.photos ?? []} />
				<div class="text">
					<h2 dir="auto">{card.type.name}</h2>
					<p class="muted">{b.t('guest.upTo', { count: card.type.maxGuests })} · {b.t('guest.nights', { count: b.nights })}</p>
					<RoomFacts {b} type={card.type} />
					{#if card.left}<p><strong>{b.t('guest.left', { count: card.left })}</strong></p>{/if}
					<RoomDetails {b} {card} />
				</div>
				<RateList {b} {card} collapsed />
			</li>
		{/each}
	</ul>
	</div>
	<div>
	{#if b.info.site.amenities.length}
		<section data-part="amenities"><h2 class="heading">{b.t('guest.amenities')}</h2>
			<ul class="ruled">{#each b.info.site.amenities as a (a)}<li>{b.t(`amenity.${a}`)}</li>{/each}</ul>
		</section>
	{/if}
	{#if reviews.count > 0}
		<section data-part="reviews"><h2 class="heading">{b.t('guest.reviews')}</h2>
			<p><strong>{b.t('guest.reviewRating', { rating: reviews.average })}{b.t('guest.comma')}{b.t('guest.reviewsCount', { count: reviews.count })}</strong></p>
			{#each reviews.recent.slice(0, 1) as r (r.createdAt + r.name)}{#if r.comment}<blockquote dir="auto">{r.comment}<cite>{r.name}</cite></blockquote>{/if}{/each}
		</section>
	{/if}
	<div data-part="about"><AboutBottom {b} /></div>
	<div class="see-again"><Button href="#rooms">{b.t('guest.seeRooms')}</Button></div>
	</div>
</main>
<GuestFooter legal={b.info.legal} slug={b.slug} name={b.info.name} credit={b.info.site.photos.length > 0} t={b.t} />

<style>
	.see-again {
		position: sticky;
		inset-block-end: var(--space-3);
		z-index: 4;
		display: flex;
		justify-content: center;
		margin-block-end: var(--space-6);
	}
	.hero img {
		display: block;
		inline-size: 100%;
		aspect-ratio: 3 / 2;
		object-fit: cover;
	}
	blockquote {
		text-wrap: balance;
	}

	.band {
		text-align: center;
		background: var(--classic-paper);
		padding: var(--space-6) var(--space-4);
		border-block-end: 3px double var(--palette-border-strong, var(--color-border));
	}
	.name {
		margin: 0;
		font: var(--classic-heading-font);
		font-size: 24px;
		line-height: 34px;
	}
	.rule {
		inline-size: 40px;
		margin: var(--space-3) auto;
		border: 0;
		border-block-start: 3px double currentColor;
	}
	.tagline {
		margin: var(--space-2) 0 0;
		font: 400 15px / 24px var(--classic-heading-family);
	}
	.welcome {
		max-inline-size: 36rem;
		margin: var(--space-4) auto;
		text-align: center;
	}
	/* Outranks the global card look whichever stylesheet loads last. */
	.card.dates {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: var(--space-3);
		padding: var(--space-3);
	}
	.dates > p {
		grid-column: 1 / -1;
		margin: 0;
	}
	.dates button {
		min-block-size: 64px;
		text-align: start;
		background: none;
		border: 0;
		border-block-end: 1px solid var(--color-border);
		font: inherit;
		color: inherit;
		cursor: pointer;
	}
	.dates .label {
		display: block;
	}
	.dates .change {
		grid-column: 1 / -1;
		border: 0;
		text-decoration: underline;
		min-block-size: 44px;
	}
	.guests {
		grid-column: 1 / -1;
		min-block-size: 52px;
	}
	.heading {
		margin-block: var(--space-6) var(--space-3);
	}
	.plate {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		margin-block-end: var(--space-4);
		padding: var(--space-4);
		background: var(--palette-surface);
		border: 1px solid var(--color-border);
	}
	.plate :global(.button.quiet) {
		padding-inline: 0;
		text-decoration: underline;
	}
	.plate h2 {
		margin: 0;
		font: var(--classic-heading-font);
		font-size: 22px;
		line-height: 30px;
	}
	.ruled {
		columns: 2;
		padding: 0;
		list-style: none;
	}
	.ruled li {
		padding-block: var(--space-2);
		border-block-end: 1px solid var(--color-border);
		break-inside: avoid;
	}
	blockquote {
		margin: var(--space-3) 0;
		font: 400 20px / 30px var(--classic-heading-family);
	}
	blockquote cite {
		display: block;
		font-style: normal;
		font: var(--font-body);
		color: var(--color-text-muted);
	}
	.loading {
		position: absolute;
		inline-size: 1px;
		block-size: 1px;
		overflow: hidden;
		clip-path: inset(50%);
	}
	.skeleton {
		display: block;
		block-size: 50vh;
		background: var(--color-surface-muted);
	}
	@media (min-width: 640px) {
		.plate {
			display: grid;
			grid-template-columns: 260px 1fr;
			gap: var(--space-4) 24px;
		}
		.plate :global([data-part='room-photos']) {
			align-self: start;
		}
		.plate :global([data-part='rates-fold']),
		.plate :global([data-part='rates']) {
			grid-column: 1 / -1;
		}
	}
	.plate + .plate {
		margin-block-start: 0;
	}
	@media (min-width: 1024px) {
		.hero img {
			block-size: 480px;
			aspect-ratio: auto;
		}
		.cols {
			display: grid;
			grid-template-columns: minmax(0, 1fr) 320px;
			grid-template-areas: 'rooms card';
			gap: 0 40px;
			align-items: start;
		}
		.cols > :global(*) {
			grid-column: 1;
		}
		.cols > .dates {
			grid-column: 2;
			grid-row: 1 / span 20;
			position: sticky;
			inset-block-start: calc(var(--guest-header-h, 56px) + 16px);
			margin-block-start: var(--space-4);
		}
		.plate {
			border-inline: 0;
			border-block-start: 0;
		}
	}
	@media (min-width: 1280px) {
		.cols {
			grid-template-columns: minmax(0, 1fr) 400px;
			gap: 0 48px;
		}
		.plate {
			grid-template-columns: 300px 1fr;
		}
	}
	@media (max-height: 500px) {
		.hero img {
			block-size: 200px;
			aspect-ratio: auto;
		}
	}
	@media (max-width: 639px) {
		.page > :global([data-part='steps']) {
			display: none;
		}
	}
</style>
