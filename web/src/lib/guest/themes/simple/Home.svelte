<script lang="ts">
	import Visit from '#lib/guest/parts/about/Visit.svelte';
	import type { Booking } from '#lib/guest/booking.svelte.ts';
	import { cancellationTerms } from '#lib/guest/cancellation.ts';
	import GuestFooter from '#lib/guest/GuestFooter.svelte';
	import { roomsSeen } from '#lib/guest/roomsSeen.ts';
	import Gallery from '#lib/guest/parts/about/Gallery.svelte';
	import Policies from '#lib/guest/parts/about/Policies.svelte';
	import Logo from '#lib/guest/parts/Logo.svelte';
	import GuestHeader from '#lib/guest/parts/GuestHeader.svelte';
	import Notices from '#lib/guest/parts/Notices.svelte';
	import Times from '#lib/guest/parts/about/Times.svelte';
	import { photoSet, photoSrc } from '#lib/guest/photos.ts';
	import Button from '#lib/ui/Button.svelte';
	import RoomRow from './RoomRow.svelte';
	import StayForm from './StayForm.svelte';

	let { b }: { b: Booking } = $props();
	let roomsOn = $state(false);
	let formOn = $state(false); // the stay form is on screen, so the bar below must not cover its button
	$effect(() => {
		void b.cards.length; // the list appears once rooms arrive
		return roomsSeen((v) => (roomsOn = v));
	});

	const photos = $derived(b.info.site.photos);
	const cover = $derived(photos.find((p) => p.cover) ?? photos[0]);
	const second = $derived(photos.find((p) => p !== cover));
	const tagline = $derived(b.siteText('tagline'));
	const description = $derived(b.siteText('description'));
	const reviews = $derived(b.info.reviews);
	const phone = $derived(b.info.legal.phone);
	const tel = $derived(`tel:${phone.replace(/[^+\d]/g, '')}`);
	// One rule is written here only when every rate shares it. Each rate shows its own either way.
	const rules = $derived([...new Set(b.info.ratePlans.filter((p) => !p.monthly).map((p) => b.t(cancellationTerms(p).key, cancellationTerms(p).params)))]);
	const from = $derived(Math.min(...b.cards.flatMap((c) => c.from ?? [])));
	const day = (iso: string) => (iso ? new Intl.DateTimeFormat(b.locale, { weekday: 'short', day: 'numeric', month: 'short', timeZone: 'UTC' }).format(new Date(`${iso}T00:00:00Z`)) : '');
</script>

{#snippet brand()}
	<a class="brand" href={`/book/${b.slug}`} aria-label={b.info.name}><Logo {b} /></a>
	{#if phone}<a class="phone" href={tel}><bdi>{phone}</bdi></a>{/if}
{/snippet}

<GuestHeader {b} {brand} />

<main id="main">
	<section class="poster" class:bare={!cover} aria-label={b.t('guest.theHotel')}>
		<div class="words">
			<h1 dir="auto" class:long={b.info.name.length > 14} class:longer={b.info.name.length > 40}>{b.info.name}</h1>
			<div>
				{#if tagline}<p class="tagline" dir="auto">{tagline}</p>{/if}
				{#if b.note('tagline')}<p>{b.note('tagline')}</p>{/if}
				{#if reviews.count > 0}
					<p class="rating">{b.t('guest.reviewRating', { rating: reviews.average })}, <a href="#reviews">{b.t('guest.reviewsCount', { count: reviews.count })}</a></p>
				{/if}
			</div>
		</div>
		{#if cover}<img src={photoSrc(b.slug, cover.id, 800)} srcset={photoSet(b.slug, cover.id)} sizes="(min-width: 1024px) 50vw, 100vw" alt={cover.caption} fetchpriority="high" />{/if}
	</section>

	<StayForm {b} onscreen={(v) => (formOn = v)} />

	<section id="rooms" aria-labelledby="rooms-title">
		<div class="head">
			<h2 id="rooms-title">{b.t('guest.rooms')}</h2>
			<p><bdi>{day(b.from)}</bdi> – <bdi>{day(b.to)}</bdi>, {b.t('guest.nights', { count: b.nights })}, {b.t('guest.adults')} {+b.adults || 1}{b.nChildren ? `, ${b.t('guest.children')} ${b.nChildren}` : ''}</p>
		</div>
		<div class="notices"><Times {b} /><Notices {b} /></div>
		{#if b.busy && !b.searched}
			<div aria-busy="true">
				<span class="hidden">{b.t('guest.loadingRooms')}</span>
				<span class="skeleton" aria-hidden="true"></span>
				<span class="skeleton" aria-hidden="true"></span>
			</div>
		{/if}
		<ul class="plain list" data-part="rooms">
			{#each b.cards as card (card.type.id)}<RoomRow {b} {card} />{/each}
		</ul>
	</section>

	<div class="two">
		{#if description || second}
			<section aria-labelledby="about-title">
				<h2 id="about-title">{b.t('guest.about')}</h2>
				{#if second}<img src={photoSrc(b.slug, second.id, 800)} srcset={photoSet(b.slug, second.id)} sizes="(min-width: 1024px) 50vw, 100vw" alt={second.caption} loading="lazy" />{/if}
				{#if description}<p class="text" dir="auto">{description}</p>{/if}
				{#if b.note('description')}<p>{b.note('description')}</p>{/if}
			</section>
		{/if}
		<section aria-labelledby="before-title">
			<h2 id="before-title">{b.t('guest.beforeYouBook')}</h2>
			{#if b.info.checkIn}<p class="time"><bdi>{b.info.checkIn}</bdi></p>{/if}
			<dl>
				{#if b.info.checkIn}<div><dt>{b.t('guest.checkinLabel')}</dt><dd>{b.t('guest.checkin.time', { time: b.info.checkIn })}</dd></div>{/if}
				{#if rules.length === 1}<div><dt>{b.t('guest.cancelRule')}</dt><dd>{rules[0]}</dd></div>{/if}
				{#if b.info.payments.length}<div><dt>{b.t('guest.paying')}</dt><dd>{b.info.payments.map((k) => b.t(`guest.pay.${k}`)).join(', ')}</dd></div>{/if}
				{#if b.info.address}<div><dt>{b.t('guest.address')}</dt><dd dir="auto">{b.info.address}</dd></div>{/if}
				{#if phone}<div><dt>{b.t('guest.phone')}</dt><dd><a href={tel}><bdi>{phone}</bdi></a></dd></div>{/if}
			</dl>
			<Policies {b} />
		</section>
	</div>

	{#if photos.length > 2}<div class="gallery"><Gallery {b} /></div>{/if}

	{#if b.info.site.amenities.length}
		<section class="amenities" aria-labelledby="amenities-title">
			<h2 id="amenities-title">{b.t('guest.amenities')}</h2>
			<ul class="plain">
				{#each b.info.site.amenities as a (a)}<li>{b.t(`amenity.${a}`)}</li>{/each}
			</ul>
		</section>
	{/if}

	{#if reviews.count > 0}
		<section id="reviews" class="reviews" aria-labelledby="reviews-title">
			<div>
				<h2 id="reviews-title">{b.t('guest.reviews')}</h2>
				<p class="time"><bdi>{reviews.average}</bdi></p>
				<p><strong>{b.t('guest.reviewRating', { rating: reviews.average })}, {b.t('guest.reviewsCount', { count: reviews.count })}</strong></p>
			</div>
			<ul class="plain">
				{#each reviews.recent as r (r.createdAt + r.name)}
					<li>
						{#if r.comment}<p class="said" dir="auto">{r.comment}</p>{/if}
						<p><strong><bdi>{r.name}</bdi>, {b.t('guest.reviewRating', { rating: r.rating })}</strong></p>
						{#if r.reply}<p class="reply"><strong>{b.t('guest.hotelReply')}.</strong> {r.reply}</p>{/if}
					</li>
				{/each}
			</ul>
		</section>
	{/if}
	<section class="find"><Visit {b} /></section>
</main>

<section class="end" aria-label={b.t('guest.findUs')}>
	<p class="name">{b.info.name}</p>
	{#if b.info.address}<p dir="auto">{b.info.address}</p>{/if}
	<p><a href={`/book/${b.slug}/manage`}>{b.t('guest.manage')}</a></p>
	<GuestFooter legal={b.info.legal} slug={b.slug} credit={b.info.site.photos.length > 0} t={b.t} />
</section>

<nav class="dock" class:away={roomsOn || formOn} aria-label={b.t('guest.menu')}>
	{#if phone}<span class="call"><Button variant="secondary" block href={tel}>{b.t('guest.call')}</Button></span>{/if}
	<span class="reserve">
		<Button block href="#rooms">{Number.isFinite(from) ? b.t('guest.reserveFrom', { amount: b.money(from) }) : b.t('guest.seeRooms')}</Button>
	</span>
</nav>

<style>
	.hidden {
		position: absolute;
		inline-size: 1px;
		block-size: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
	a {
		color: inherit;
	}
	h2 {
		font: 900 30px / 34px var(--font-family);
	}
	.brand {
		margin-inline-end: auto;
	}
	.phone,
	.rating a,
	dd a,
	.end a {
		display: inline-flex;
		align-items: center;
		min-block-size: 44px;
		min-inline-size: 44px;
		font-weight: 700;
	}
	@media (max-width: 1023px) {
		.phone {
			display: none;
		}
	}
	.poster {
		display: flex;
		flex-direction: column;
		background: var(--simple-sun);
	}
	.words {
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		gap: 16px;
		min-inline-size: 0;
		padding: var(--simple-pad);
	}
	h1 {
		font: 900 52px / 52px var(--font-family);
		letter-spacing: -0.01em;
		overflow-wrap: anywhere;
	}
	h1.longer {
		font-size: 36px;
		line-height: 40px;
	}
	.tagline {
		font: 700 20px / 26px var(--font-family);
		margin-block-end: 8px;
	}
	.rating {
		font-size: var(--font-size-sm);
		font-weight: 700;
	}
	.poster img {
		display: block;
		inline-size: 100%;
		aspect-ratio: 1;
		object-fit: cover;
		border-block-start: var(--simple-rule);
	}
	.head {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: 8px 24px;
		padding: var(--simple-pad);
		border-block-end: var(--simple-rule);
		font-weight: 700;
	}
	#rooms,
	#reviews {
		scroll-margin-block-start: 8px;
	}
	.notices {
		padding-inline: var(--simple-pad);
	}
	.list {
		gap: 0;
	}
	.skeleton {
		display: block;
		block-size: 240px;
		border-block-end: var(--simple-rule);
		background: var(--palette-surface-muted);
	}
	.two {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		border-block-end: var(--simple-rule);
	}
	.two section {
		display: flex;
		flex-direction: column;
		gap: 16px;
		min-inline-size: 0;
		padding: var(--simple-pad);
	}
	.two section + section {
		border-block-start: var(--simple-rule);
	}
	.two img {
		display: block;
		inline-size: 100%;
		aspect-ratio: 20 / 13;
		object-fit: cover;
	}
	.two :global(h3) {
		font: var(--font-body-strong);
	}
	.time {
		font: 900 56px / 58px var(--font-family);
	}
	dl {
		margin: 0;
	}
	dl div {
		padding-block: 12px;
		border-block-start: var(--simple-line);
	}
	dt {
		font-weight: 700;
	}
	dd {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.gallery {
		padding: var(--simple-pad);
		border-block-end: var(--simple-rule);
	}
	.amenities {
		display: flex;
		flex-direction: column;
		gap: 20px;
		padding: var(--simple-pad);
		background: var(--simple-sun);
		border-block-end: var(--simple-rule);
	}
	.amenities ul {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
		gap: 0 var(--simple-pad);
	}
	.amenities li {
		padding-block: 8px;
		border-block-start: var(--simple-line);
		font: 900 24px / 30px var(--font-family);
	}
	.reviews {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		align-content: start;
		gap: 24px;
		padding: var(--simple-pad);
	}
	.reviews ul {
		gap: 0;
	}
	.reviews li {
		padding-block: 16px;
		border-block-start: var(--simple-line);
	}
	.said {
		font-size: 22px;
		line-height: 30px;
		margin-block-end: 8px;
	}
	.reply {
		margin-block-start: 12px;
		padding-inline-start: 12px;
		border-inline-start: var(--simple-rule);
		font-size: var(--font-size-sm);
	}
	.end {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 4px;
		padding: 32px var(--simple-pad);
		background: var(--palette-text);
		color: var(--palette-surface);
		border-block-start: var(--simple-rule);
	}
	.name {
		font: 900 44px / 48px var(--font-family);
		overflow-wrap: anywhere;
	}
	.end :global(footer) {
		padding: 16px 0 0;
		border: 0;
		font-size: 15px;
		line-height: 22px;
	}
	.end :global(footer),
	.end :global(footer a),
	.end :global(footer p) {
		color: var(--palette-surface);
	}
	.dock.away {
		display: none;
	}
	.dock {
		position: sticky;
		inset-block-end: 0;
		z-index: 4;
		display: flex;
		gap: 8px;
		padding: 12px;
		background: var(--simple-sun);
		border-block-start: var(--simple-rule);
	}
	.call {
		flex: 1;
	}
	.reserve {
		flex: 2;
		min-inline-size: 0;
	}
	.call :global(.button) {
		background: var(--palette-surface);
		color: var(--color-text);
		text-decoration: none;
	}
	@media (min-width: 1024px) {
		.poster {
			display: grid;
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		}
		.bare {
			grid-template-columns: minmax(0, 1fr);
		}
		h1 {
			font-size: min(176px, 12vw);
			line-height: 0.89;
		}
		h1.long {
			font-size: 96px;
			line-height: 92px;
		}
		h1.longer {
			font-size: 64px;
			line-height: 66px;
		}
		.bare h1 {
			font-size: 144px;
			line-height: 136px;
		}
		.bare h1.longer {
			font-size: 96px;
			line-height: 92px;
		}
		.tagline {
			font-size: 40px;
			line-height: 46px;
			max-inline-size: 560px;
			margin-block-end: 24px;
		}
		.poster img {
			border: 0;
		}
		h2 {
			font-size: 40px;
			line-height: 44px;
		}
		.two {
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		}
		.two section:only-child {
			grid-column: 1 / -1;
		}
		.two section + section {
			border-block-start: 0;
			border-inline-start: var(--simple-rule);
		}
		.time {
			font-size: 64px;
			line-height: 64px;
		}
		.amenities ul {
			grid-template-columns: repeat(3, minmax(0, 1fr));
			gap: 0 32px;
		}
		.reviews {
			grid-template-columns: 320px minmax(0, 1fr);
			gap: 32px;
		}
		.name {
			font-size: 88px;
			line-height: 92px;
		}
		.dock {
			display: none;
		}
	}
	.find {
		max-inline-size: 72rem;
		margin-inline: auto;
		padding: var(--space-8) var(--space-4);
	}
</style>
