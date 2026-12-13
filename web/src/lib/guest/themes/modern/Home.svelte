<script lang="ts">
	import AboutBottom from '#lib/guest/parts/about/AboutBottom.svelte';
	import type { Booking } from '#lib/guest/booking.svelte.ts';
	import GuestFooter from '#lib/guest/GuestFooter.svelte';
	import { below } from '#lib/guest/narrow.ts';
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
	const reviews = $derived(b.info.reviews);
	// The first sentence past 160 characters ends the visible part; the rest folds behind See more.
	const cut = $derived.by(() => {
		const at = (description?.length ?? 0) < 200 ? -1 : description.indexOf('. ', 160);
		return at < 0 ? [description ?? '', ''] : [description.slice(0, at + 1), description.slice(at + 2)];
	});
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
			<summary aria-label={b.t('guest.menu')}><Icon name="list" /><span class="mt">&nbsp;{b.t('guest.menu')}</span></summary>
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
		{#if tagline}<h1 class="hidden">{b.info.name}</h1><p class="slogan" dir="auto">{tagline}</p>{:else}<h1 dir="auto">{b.info.name}</h1>{/if}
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
				<bdi>{day(b.from)}</bdi> – <bdi>{day(b.to)}</bdi>{b.t('guest.comma')}{b.t('guest.nights', { count: b.nights })}{b.t('guest.comma')}{b.t('guest.adults')} {+b.adults || 1}{b.nChildren ? `${b.t('guest.comma')}${b.t('guest.children')} ${b.nChildren}` : ''}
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
				{#if description}<p class="text" dir="auto">{cut[0]}</p>{#if cut[1]}<details class="more"><summary>{b.t('guest.seeMore')}</summary><p class="text" dir="auto">{cut[1]}</p></details>{/if}{/if}
				{#if b.note('description')}<p>{b.note('description')}</p>{/if}
			</div>
		</section>
	{/if}


	{#if b.info.site.amenities.length}
		<section class="amenities">
			<h2>{b.t('guest.amenities')}</h2>
			<ul>{#each b.info.site.amenities as a (a)}<li>{b.t(`amenity.${a}`)}</li>{/each}</ul>
		</section>
	{/if}

	{#if reviews.count > 0}
		<section id="reviews" class="halves reviews">
			<div class="navy average">
				<h2>{b.t('guest.reviews')}</h2>
				<p class="figure"><bdi>{reviews.average}</bdi></p>
				<p>{b.t('guest.reviewRating', { rating: reviews.average })}{b.t('guest.comma')}{b.t('guest.reviewsCount', { count: reviews.count })}</p>
			</div>
			<ul class="plain said">
				{#each reviews.recent.slice(0, 2) as r (r.createdAt + r.name)}
					<li>
						{#if r.comment}<p class="quote" dir="auto">{r.comment}</p>{/if}
						<p class="by"><bdi>{r.name}</bdi>{b.t('guest.comma')}{b.t('guest.reviewRating', { rating: r.rating })}</p>
						{#if r.reply}<p class="reply"><strong>{b.t('guest.hotelReply')}.</strong> <bdi>{r.reply}</bdi></p>{/if}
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
		font: 600 18px / 25px var(--modern-serif);
	}
	.brand span {
		overflow-wrap: normal;
		hyphens: manual;
		display: block;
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
		min-block-size: 44px;
		list-style: none;
		cursor: pointer;
	}
	@media (max-width: 479px) {
		.mt {
			display: none;
		}
	}
	.menu nav {
		position: absolute;
		inset-inline-end: 0;
		display: flex;
		flex-direction: column;
		min-inline-size: 200px;
		padding: 8px 20px;
		background: var(--palette-surface);
		border: 1px solid var(--palette-border-strong);
		z-index: 6;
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
		cursor: zoom-in;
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
		padding: 24px var(--modern-pad) 56px;
		background: var(--modern-navy);
		color: var(--modern-on-navy);
	}
	h1,
	.headline .slogan {
		margin: 0;
		font: 600 32px / 36px var(--modern-serif);
		letter-spacing: -0.02em;
		overflow-wrap: anywhere;
		text-wrap: balance;
	}
	.headline p {
		margin: 8px 0 0;
		font-size: 15px;
		line-height: 22px;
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
		padding: 16px var(--modern-pad) 16px;
	}
	.head h2 {
		margin: 0;
	}
	.head p {
		margin: 0;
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
	.rooms {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 16px;
		padding-inline: var(--modern-pad);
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
		aspect-ratio: 4 / 3;
		object-fit: cover;
	}
	.navy,
	.said,
	.links {
		min-inline-size: 0;
		padding: 24px var(--modern-pad);
	}
	.navy {
		display: flex;
		flex-direction: column;
		justify-content: center;
		gap: 12px;
		background: var(--modern-navy);
		color: var(--modern-on-navy);
	}
	.navy h2 {
		margin: 0;
	}
	.words :global(h3) {
		font: var(--font-body-strong);
	}
	.words :global(.muted) {
		color: var(--modern-on-navy);
	}
	.text {
		margin: 0;
	}
	.more summary {
		display: flex;
		align-items: center;
		min-block-size: 44px;
		font-weight: 600;
		text-decoration: underline;
		cursor: pointer;
	}
	.amenities {
		padding: 16px var(--modern-pad);
		background: var(--modern-apricot);
	}
	.amenities ul {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		max-inline-size: 1200px;
		margin: 12px 0 0;
		padding: 0;
		list-style: none;
	}
	.amenities li {
		padding: 6px 14px;
		border: 1px solid currentColor;
		border-radius: 999px;
		font: 600 16px / 24px var(--modern-serif);
	}
	.figure {
		margin: 0;
		font: 600 48px / 56px var(--modern-serif);
	}
	.average p:last-child {
		margin: 0;
		font-size: 22px;
		line-height: 28px;
	}
	.said {
		display: grid;
		gap: 0;
	}
	.said li {
		padding-block: 16px;
		border-block-start: 1px solid var(--palette-border);
	}
	.said li:first-child {
		border: 0;
	}
	.quote {
		margin: 0;
		font: 600 24px / 32px var(--modern-serif);
		text-wrap: balance;
	}
	.by {
		margin: 8px 0 0;
		font-size: 14px;
		color: var(--color-text-muted);
	}
	.reply {
		margin: 12px 0 0;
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
	@media (min-width: 640px) {
		.rooms {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	@media (max-height: 500px) {
		.sticky {
			position: static;
		}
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
		.hero img,
		.heroPhoto {
			block-size: 680px;
		}
		.headline {
			padding-block: 40px;
		}
		h1 {
			font-size: 80px;
			line-height: 84px;
		}
		/* A tagline is a sentence, not a name. */
		.headline .slogan {
			font-size: 56px;
			line-height: 62px;
		}
		.pad {
			inline-size: min(1200px, 100% - 64px);
		}
		.bare {
			display: flex;
		}
		.bare .headline {
			flex: 1;
		}
		h2 {
			font-size: 48px;
			line-height: 54px;
		}
		.head {
			padding-block: 96px 56px;
		}
		.rooms {
			gap: 64px;
			grid-template-columns: minmax(0, 1fr);
			inline-size: min(1200px, 100% - 64px);
			margin-inline: auto;
			padding: 0 0 96px;
		}
		.halves > img {
			aspect-ratio: auto;
			min-block-size: 720px;
			block-size: 0;
			block-size: 100%;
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
			font-size: 120px;
			line-height: 130px;
		}
		.amenities {
			padding-block: 96px;
		}
		.amenities li {
			font-size: 20px;
			line-height: 28px;
		}
		.big {
			font-size: 40px;
			line-height: 48px;
		}
	}
</style>
