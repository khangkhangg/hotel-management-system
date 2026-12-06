<script lang="ts">
	import AboutBottom from '#lib/guest/parts/about/AboutBottom.svelte';
	import type { Booking } from '#lib/guest/booking.svelte.ts';
	import GuestFooter from '#lib/guest/GuestFooter.svelte';
	import { below } from '#lib/guest/narrow.ts';
	import Gallery from '#lib/guest/parts/about/Gallery.svelte';
	import Logo from '#lib/guest/parts/Logo.svelte';
	import GuestHeader from '#lib/guest/parts/GuestHeader.svelte';
	import Notices from '#lib/guest/parts/Notices.svelte';
	import Times from '#lib/guest/parts/about/Times.svelte';
	import { photoSet, photoSrc } from '#lib/guest/photos.ts';
	import Icon from '#lib/ui/Icon.svelte';
	import PhotoViewer from '#lib/guest/PhotoViewer.svelte';
	import RoomBand from './RoomBand.svelte';
	import SearchBar from './SearchBar.svelte';

	let { b }: { b: Booking } = $props();
	const narrow = below(1024);
	let hero = $state<HTMLElement>();
	let stuck = $state(false);
	let viewing = $state(false);

	const photos = $derived(b.info.site.photos);
	const cover = $derived(photos.find((p) => p.cover) ?? photos[0]);
	const second = $derived(photos.find((p) => p !== cover));
	const tagline = $derived(b.siteText('tagline'));
	const description = $derived(b.siteText('description'));
	const amenities = $derived(new Intl.ListFormat(b.locale, { type: 'unit', style: 'short' }).format(b.info.site.amenities.map((a) => b.t(`amenity.${a}`))));
	const reviews = $derived(b.info.reviews);
	const day = (iso: string) => (iso ? new Intl.DateTimeFormat(b.locale, { weekday: 'short', day: 'numeric', month: 'short', timeZone: 'UTC' }).format(new Date(`${iso}T00:00:00Z`)) : '');

	// The search bar moves into the header once the hero has left the screen.
	$effect(() => {
		if (!hero || typeof IntersectionObserver === 'undefined') return;
		const watch = new IntersectionObserver(([entry]) => (stuck = !entry.isIntersecting), { rootMargin: `-${getComputedStyle(document.documentElement).getPropertyValue("--guest-header-h") || "56px"} 0px 0px 0px` });
		watch.observe(hero);
		return () => watch.disconnect();
	});
</script>

{#snippet brand()}
	<a class="brand" href={`/book/${b.slug}`}><Logo {b} /><span>{b.info.name}</span></a>
{/snippet}

{#snippet anchors()}
	<a href="#rooms">{b.t('guest.rooms')}</a>
	{#if reviews.count > 0}<a href="#reviews">{b.t('guest.reviews')}</a>{/if}
{/snippet}

{#snippet links()}
	{#if narrow.current}
		<details class="menu">
			<summary><Icon name="list" />&nbsp;{b.t('guest.menu')}</summary>
			<nav aria-label={b.t('guest.menu')}>
				{@render anchors()}
				<a href={`/book/${b.slug}/manage`}>{b.t('guest.manage')}</a>
			</nav>
		</details>
	{:else if stuck}
		<div class="inHeader"><SearchBar {b} narrow={false} /></div>
	{:else}
		<nav class="top" aria-label={b.t('guest.contents')}>{@render anchors()}</nav>
	{/if}
{/snippet}

<GuestHeader {b} {brand} {links} />

<section class="hero" class:bare={!cover} bind:this={hero} aria-label={b.t('guest.theHotel')}>
	<div class="headline">
		<h1 dir="auto">{#if tagline}<span class="hidden">{b.info.name}. </span>{tagline}{:else}{b.info.name}{/if}</h1>
		{#if b.note('tagline')}<p>{b.note('tagline')}</p>{/if}
	</div>
	{#if cover}<button type="button" class="heroPhoto" aria-label={cover.caption || b.t('guest.photos')} onclick={() => (viewing = true)}><img src={photoSrc(b.slug, cover.id, 800)} srcset={photoSet(b.slug, cover.id)} sizes="(min-width: 1024px) 50vw, 100vw" alt={cover.caption} fetchpriority="high" /></button>{#if viewing}<PhotoViewer photos={[{ src: photoSrc(b.slug, cover.id, 1600), caption: cover.caption }]} start={0} t={b.t} onclose={() => (viewing = false)} />{/if}{/if}
</section>

{#if narrow.current}
	<div class="across sticky"><SearchBar {b} narrow /></div>
{:else}
	<div class="across">{#if !stuck}<SearchBar {b} narrow={false} />{/if}</div>
{/if}

<main id="main">
	<section id="rooms" aria-labelledby="rooms-title">
		<div class="head">
			<h2 id="rooms-title">{b.t('guest.rooms')}</h2>
			<p>
				<bdi>{day(b.from)}</bdi> – <bdi>{day(b.to)}</bdi>, {b.t('guest.nights', { count: b.nights })}, {b.t('guest.adults')} {+b.adults || 1}{b.nChildren ? `, ${b.t('guest.children')} ${b.nChildren}` : ''}
			</p>
		</div>
		<div class="pad">
			{#if b.seller}<p><strong>{b.t('guest.sellerPrice', { name: b.info.sellerName })}</strong> {b.t('guest.sellerNote')}</p>{/if}
			<Times {b} /><Notices {b} />
		</div>
		{#if b.busy && !b.searched}
			<div aria-busy="true">
				<span class="hidden">{b.t('guest.loadingRooms')}</span>
				<span class="skeleton" aria-hidden="true"></span>
				<span class="skeleton" aria-hidden="true"></span>
			</div>
		{/if}
		<ul class="plain rooms" data-part="rooms">
			{#each b.cards as card, i (card.type.id)}<RoomBand {b} {card} flip={i % 2 === 1} />{/each}
		</ul>
	</section>

	{#if description}
		<section class="halves">
			{#if second}<img src={photoSrc(b.slug, second.id, 800)} srcset={photoSet(b.slug, second.id)} sizes="(min-width: 1024px) 50vw, 100vw" alt={second.caption} loading="lazy" />{/if}
			<div class="navy words" class:wide={!second}>
				<h2>{b.t('guest.theHotel')}</h2>
				{#if description}<p class="text" dir="auto">{description}</p>{/if}
				{#if b.note('description')}<p>{b.note('description')}</p>{/if}
			</div>
		</section>
	{/if}

	{#if photos.length > 2}<div class="pad gallery"><Gallery {b} /></div>{/if}

	{#if b.info.site.amenities.length}
		<section class="amenities">
			<h2>{b.t('guest.amenities')}</h2>
			<p>{amenities}.</p>
		</section>
	{/if}

	{#if reviews.count > 0}
		<section id="reviews" class="halves reviews">
			<div class="navy average">
				<h2>{b.t('guest.reviews')}</h2>
				<p class="figure"><bdi>{reviews.average}</bdi></p>
				<p>{b.t('guest.reviewRating', { rating: reviews.average })}, {b.t('guest.reviewsCount', { count: reviews.count })}</p>
			</div>
			<ul class="plain said">
				{#each reviews.recent.slice(0, 2) as r (r.createdAt + r.name)}
					<li>
						{#if r.comment}<p class="quote" dir="auto">{r.comment}</p>{/if}
						<p class="by"><bdi>{r.name}</bdi>, {b.t('guest.reviewRating', { rating: r.rating })}</p>
						{#if r.reply}<p class="reply"><strong>{b.t('guest.hotelReply')}.</strong> {r.reply}</p>{/if}
					</li>
				{/each}
			</ul>
		</section>
	{/if}
	<AboutBottom {b} />
</main>

<section class="halves foot" aria-label={b.t('guest.contact')}>
	<div class="navy">
		<p class="big">{b.info.name}</p>
		{#if b.info.address}<p dir="auto">{b.info.address}</p>{/if}
	</div>
	<div class="links">
		<nav aria-label={b.t('guest.menu')}>
			{@render anchors()}
		</nav>
		<GuestFooter legal={b.info.legal} slug={b.slug} name={b.info.name} manage credit={b.info.site.photos.length > 0} t={b.t} />
	</div>
</section>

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
		font: 600 32px / 38px var(--modern-serif);
	}
	.brand,
	.top a,
	.menu a,
	.links nav a,
	.big {
		display: inline-flex;
		align-items: center;
		min-block-size: 44px;
		min-inline-size: 44px;
		text-decoration: none;
	}
	.brand {
		gap: 8px;
		min-inline-size: 0;
		font: 600 22px / 26px var(--modern-serif);
		overflow-wrap: anywhere;
	}
	.brand span {
		overflow-wrap: normal;
		hyphens: manual;
		display: block;
		
		line-clamp: 2;
		overflow: hidden;
	}
	.top {
		display: flex;
		gap: 32px;
		margin-inline-start: auto;
	}
	.top + :global(.actions) {
		margin-inline-start: 0;
	}
	.inHeader {
		flex: 1;
		max-inline-size: 760px;
		block-size: 52px;
		margin-inline: auto;
	}
	.inHeader :global(.cell) {
		padding-inline: 12px;
	}
	.inHeader :global(.cell .label),
	.inHeader :global(.cell strong) {
		font-size: 13px;
		line-height: 18px;
	}
	.menu {
		order: 2;
		position: relative;
	}
	.menu summary {
		justify-content: center;
		min-inline-size: 44px;
		list-style: none;
		color: var(--color-text);
	}
	.menu nav {
		position: absolute;
		inset-inline-end: 0;
		display: flex;
		flex-direction: column;
		min-inline-size: 200px;
		padding: 8px 20px;
		background: var(--palette-surface);
		border: 1px solid var(--palette-border);
	}
	@media (max-width: 1023px) {
		.menu + :global(.actions) {
			order: 1;
		}
	}
	.hero {
		display: flex;
		flex-direction: column-reverse;
	}
	.heroPhoto {
		display: block;
		padding: 0;
		border: 0;
		background: none;
	}
	.hero img {
		display: block;
		inline-size: 100%;
		aspect-ratio: 3 / 2;
		object-fit: cover;
	}
	.headline {
		display: flex;
		flex-direction: column;
		justify-content: center;
		min-inline-size: 0;
		padding: 24px var(--modern-pad) 60px;
		background: var(--modern-navy);
		color: var(--modern-on-navy);
	}
	h1 {
		font: 600 44px / 48px var(--modern-serif);
		letter-spacing: -0.02em;
		text-wrap: balance;
	}
	.across {
		position: relative;
		z-index: 2;
		block-size: 72px;
		inline-size: min(960px, 100% - 40px);
		margin: -36px auto 0;
	}
	.sticky {
		position: sticky;
		inset-block-start: var(--guest-header-h, 56px);
		z-index: 4;
		block-size: auto;
	}
	.head {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: end;
		gap: 8px 24px;
		padding: 40px var(--modern-pad) 24px;
	}
	.head p {
		color: var(--color-text-muted);
		font-size: 15px;
	}
	#rooms,
	#reviews {
		scroll-margin-block-start: 140px;
	}
	/* Same width as the search bar above it (.across), so the waitlist box lines up with it. */
	.pad {
		inline-size: min(960px, 100% - 40px);
		margin-inline: auto;
	}
	.gallery {
		padding-block: 32px;
	}
	.rooms {
		gap: 0;
	}
	.skeleton {
		display: block;
		block-size: 360px;
		margin-block-end: 2px;
		background: var(--palette-surface-muted);
	}
	.halves {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
	}
	.halves > img {
		display: block;
		inline-size: 100%;
		block-size: 100%;
		aspect-ratio: 4 / 5;
		object-fit: cover;
	}
	.navy,
	.said,
	.links {
		min-inline-size: 0;
		padding: 40px var(--modern-pad);
	}
	.navy {
		display: flex;
		flex-direction: column;
		justify-content: center;
		gap: 24px;
		background: var(--modern-navy);
		color: var(--modern-on-navy);
	}
	.words :global(h3) {
		font: var(--font-body-strong);
	}
	.words :global(.muted) {
		color: var(--modern-on-navy);
	}
	.amenities {
		padding: 48px var(--modern-pad);
		background: var(--modern-apricot);
	}
	.amenities p {
		max-inline-size: 1200px;
		margin-block-start: 24px;
		font: 600 32px / 44px var(--modern-serif);
	}
	.figure {
		font: 600 120px / 130px var(--modern-serif);
	}
	.said {
		gap: 0;
	}
	.said li {
		padding-block: 24px;
		border-block-start: 1px solid var(--palette-border);
	}
	.said li:first-child {
		border: 0;
	}
	.quote {
		font: 600 26px / 34px var(--modern-serif);
		text-wrap: balance;
	}
	.by {
		margin-block-start: 8px;
		font-size: 14px;
		color: var(--color-text-muted);
	}
	.reply {
		margin-block-start: 12px;
		padding-inline-start: 16px;
		border-inline-start: 4px solid var(--modern-apricot);
		font-size: 15px;
	}
	.foot {
		border-block-start: 1px solid var(--palette-border);
	}
	.foot .navy {
		gap: 4px;
	}
	.big {
		font: 600 28px / 40px var(--modern-serif);
		overflow-wrap: anywhere;
	}
	.links nav {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		font-weight: 600;
	}
	.links :global(footer) {
		margin-block-start: 24px;
		padding: 0;
		border: 0;
		font-size: 14px;
		line-height: 20px;
	}
	.links :global(footer a) {
		color: var(--color-text);
	}
	@media (min-width: 1024px) {
		.hero,
		.halves {
			display: grid;
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		}
		.hero {
			block-size: 680px;
		}
		.hero img {
			block-size: 680px;
		}
		.headline {
			padding-block: 40px;
		}
		.bare {
			display: flex;
		}
		.bare .headline {
			flex: 1;
		}
		h1 {
			font-size: 80px;
			line-height: 84px;
		}
		h2 {
			font-size: 48px;
			line-height: 54px;
		}
		.head {
			padding-block: 96px 56px;
		}
		.halves > img {
			aspect-ratio: auto;
			min-block-size: 720px;
			block-size: 0;
		}
		.wide {
			grid-column: 1 / -1;
		}
		.navy,
		.said,
		.links {
			padding-block: 96px;
		}
		.said {
			padding-block: 64px;
		}
		.reviews .average {
			order: 1;
		}
		.figure {
			font-size: 280px;
			line-height: 290px;
		}
		.amenities {
			padding-block: 120px;
		}
		.amenities p {
			font-size: 64px;
			line-height: 80px;
		}
		.big {
			font-size: 48px;
			line-height: 60px;
		}
	}
	main {
		--bottom-heading: 600 28px / 36px var(--modern-serif);
	}
	@media (max-height: 500px) {
		.sticky {
			position: static;
		}
	}
</style>
