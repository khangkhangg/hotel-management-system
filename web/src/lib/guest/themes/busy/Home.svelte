<script lang="ts">
	import Visit from '#lib/guest/parts/about/Visit.svelte';
	import Button from '#lib/ui/Button.svelte';
	import GuestFooter from '../../GuestFooter.svelte';
	import PhotoViewer from '../../PhotoViewer.svelte';
	import Amenities from '../../parts/about/Amenities.svelte';
	import Description from '../../parts/about/Description.svelte';
	import Reviews from '../../parts/about/Reviews.svelte';
	import Notices from '../../parts/Notices.svelte';
	import Times from '../../parts/about/Times.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import { cancellationTerms } from '../../cancellation.ts';
	import { offered } from '../../locale.ts';
	import { photoSet, photoSrc } from '../../photos.ts';
	import Crest from './Crest.svelte';
	import { day, party, range } from './dates.ts';
	import Header from './Header.svelte';
	import Room from './Room.svelte';
	import StaySheet from './StaySheet.svelte';

	let { b }: { b: Booking } = $props();
	let open = $state(false);
	let viewing = $state<number | null>(null);

	const info = $derived(b.info);
	const phone = $derived(info.legal.phone);
	const tel = $derived(`tel:${phone.replace(/[^+\d]/g, '')}`);
	const address = $derived(info.address || info.legal.address);
	const cover = $derived(info.site.photos.find((p) => p.cover));
	const photos = $derived(info.site.photos.filter((p) => !p.cover));
	const from = $derived(Math.min(...b.cards.flatMap((c) => (c.from === null ? [] : [c.from]))));
	const priced = $derived(Number.isFinite(from) ? b.t('guest.roomsFrom', { amount: b.money(from) }) : '');
	const rating = $derived(
		info.reviews.count > 0 ? `${b.t('guest.reviewRating', { rating: info.reviews.average })} · ${b.t('guest.reviewsCount', { count: info.reviews.count })}` : ''
	);
	const payments = $derived(info.payments.map((k) => b.t(`guest.pay.${k}`)).join(', '));
	const rules = $derived([...new Set(info.ratePlans.filter((p) => !p.monthly).map((p) => b.t(cancellationTerms(p).key, cancellationTerms(p).params)))]);
	const policies = $derived(
		[
			['guest.cancelling', rules.join(' ')],
			['guest.taxes', info.legal.vatPercent > 0 ? b.t('guest.vatIncluded', { rate: info.legal.vatPercent }) : ''],
			['guest.paying', payments],
			...b.policyItems.map(([field, text]) => [`guest.policy.${field}`, text])
		].filter(([, text]) => text)
	);
	const contents = $derived(
		(
			[
				['rooms', 'guest.rooms', info.roomTypes.length],
				['photos', 'guest.photos', photos.length],
				['amenities', 'guest.amenities', info.site.amenities.length],
				['reviews', 'guest.reviews', info.reviews.count],
				['policies', 'guest.policies', policies.length]
			] as const
		).filter(([, , count]) => count > 0)
	);
	// A count, not native names: those would download every script's font.
	const facts = $derived(
		[
			['guest.checkinLabel', info.checkIn],
			['guest.paying', payments],
			['guest.language', b.t('guest.languages', { count: offered().length })],
			['guest.phone', phone]
		].filter(([, text]) => text)
	);

	const toRooms = () => document.getElementById('rooms')?.scrollIntoView?.();
	async function search() {
		await b.search();
		toRooms();
	}
	function show() {
		if (b.nights < 1) open = true;
		else if (b.searched) toRooms();
		else search();
	}
</script>

<div class="busy">
	<section class="hero" class:bare={!cover} aria-label={info.name}>
		{#if cover}
			<img src={photoSrc(b.slug, cover.id, 800)} srcset={photoSet(b.slug, cover.id)} sizes="100vw" alt={cover.caption} fetchpriority="high" />
		{/if}
		<div class="top"><Header {b} /></div>
		<div class="title">
			<h1>{info.name}</h1>
			{#if b.siteText('tagline')}
				<p class="tagline" dir="auto">{b.siteText('tagline')}</p>
				{#if b.note('tagline')}<p class="meta">{b.note('tagline')}</p>{/if}
			{/if}
			<p class="meta">
				{#if rating}<a href="#reviews">{rating}</a>{/if}
				{#if address}<bdi>{address}</bdi>{/if}
			</p>
		</div>
	</section>

	<section class="book" data-part="book-bar" aria-label={b.t('guest.chooseDates')}>
		{#if phone}<a class="call" href={tel}>{b.t('guest.call')}</a>{/if}
		<button type="button" class="compact" data-part="date-open" onclick={() => (open = true)}>
			<bdi>{range(b)}</bdi><span class="visually-hidden">{b.t('guest.change')}</span>
		</button>
		{#each [['guest.arrive', day(b, b.from)], ['guest.leave', day(b, b.to)], ['guest.guests', party(b)]] as [key, value] (key)}
			<button type="button" class="field" data-part="date-open" onclick={() => (open = true)}>
				<span class="label">{b.t(key)}</span><bdi>{value}</bdi>
			</button>
		{/each}
		<p class="from">
			{#if priced}<span class="label">{b.t('guest.nights', { count: b.nights })}, {b.t('guest.withTaxes')}</span><bdi>{priced}</bdi>{/if}
		</p>
		<span class="go">
			<Button disabled={b.busy} onclick={show}><span class="wide">{b.t('guest.search')}</span><span class="narrow">{priced || b.t('guest.search')}</span></Button>
		</span>
	</section>
	<StaySheet {b} bind:open onsearch={search} />

	<main id="main">
		<nav class="contents" data-part="contents" aria-label={b.t('guest.contents')}>
			<span class="mark"><Crest {b} size={48} /></span>
			<ul>
				{#each contents as [id, key, count] (id)}
					<li><a href="#{id}"><span>{b.t(key)}</span><span class="rule"></span><span class="count">{count}</span></a></li>
				{/each}
			</ul>
			<dl>
				{#each facts as [key, text] (key)}<div><dt>{b.t(key)}</dt><dd><bdi>{text}</bdi></dd></div>{/each}
			</dl>
		</nav>

		<section id="rooms" class="band">
			<h2>{b.t('guest.rooms')}</h2>
			<p class="muted"><bdi>{range(b)}</bdi> · {party(b)}</p>
			{#if b.seller}
				<p><strong>{b.t('guest.sellerPrice', { name: info.sellerName })}</strong> <span class="muted">{b.t('guest.sellerNote')}</span></p>
			{/if}
			<div class="notices"><Times {b} /><Notices {b} /></div>
			{#if b.busy && !b.searched}<p role="status">{b.t('guest.loadingRooms')}</p>{/if}
			<ul class="rooms" data-part="rooms">
				{#each b.cards as card (card.type.id)}<Room {b} {card} />{/each}
			</ul>
		</section>

		{#if b.siteText('description')}
			<section class="band white about"><Description {b} /></section>
		{/if}

		{#if photos.length}
			<section id="photos" class="band lagoon">
				<h2>{b.t('guest.photos')}</h2>
				<ul class="gallery">
					{#each photos as photo, n (photo.id)}
						<li>
							<figure>
								<button type="button" aria-label={b.t('guest.openPhoto', { n: n + 1 })} onclick={() => (viewing = n)}>
									<img src={photoSrc(b.slug, photo.id, 800)} srcset={photoSet(b.slug, photo.id)} sizes="(min-width: 1024px) 740px, 100vw" alt="" loading="lazy" />
								</button>
								{#if photo.caption}<figcaption>{photo.caption}</figcaption>{/if}
							</figure>
						</li>
					{/each}
				</ul>
				{#if viewing !== null}
					<PhotoViewer photos={photos.map((p) => ({ src: photoSrc(b.slug, p.id), caption: p.caption }))} start={viewing} t={b.t} onclose={() => (viewing = null)} />
				{/if}
			</section>
		{/if}

		{#if info.site.amenities.length}<section id="amenities" class="band amenities"><Amenities {b} /></section>{/if}
		{#if info.reviews.count > 0}<section id="reviews" class="band white reviews"><Reviews {b} /></section>{/if}

		<section class="band pair">
			{#if address}
				<div>
					<h2>{b.t('guest.location')}</h2>
					<p class="address"><bdi>{address}</bdi></p>
					<dl class="ruled">
						{#if info.checkIn}<div><dt>{b.t('guest.checkinLabel')}</dt><dd><bdi>{info.checkIn}</bdi></dd></div>{/if}
						{#if phone}<div><dt>{b.t('guest.phone')}</dt><dd><a href={tel}><bdi dir="ltr">{phone}</bdi></a></dd></div>{/if}
					</dl>
				</div>
			{/if}
			{#if policies.length}
				<div id="policies">
					<h2>{b.t('guest.policies')}</h2>
					<dl class="ruled">
						{#each policies as [key, text] (key)}<div><dt>{b.t(key)}</dt><dd dir="auto">{text}</dd></div>{/each}
					</dl>
					{#if b.policyItems.some(([field]) => b.machine(field))}<p class="muted">{b.t('guest.machine')}</p>{/if}
				</div>
			{/if}
		</section>
		<section class="find"><Visit {b} /></section>
	</main>

	<div class="end">
		<section class="sign" aria-label={b.t('guest.findUs')}>
			<p>{#if address}<bdi>{address}</bdi>{/if}</p>
			<div><Crest {b} size={80} /><p>{info.name}</p></div>
			<p>{#if phone}<a href={tel}><bdi dir="ltr">{phone}</bdi></a>{/if}</p>
		</section>
		<GuestFooter legal={info.legal} slug={b.slug} credit={b.info.site.photos.length > 0} t={b.t} />
	</div>
</div>

<style>
	.busy {
		padding-block-end: var(--busy-bar);
	}
	h2,
	p,
	figure,
	dl,
	dd {
		margin: 0;
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.hero {
		position: relative;
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		min-block-size: calc(100svh - var(--busy-bar));
		margin-block-end: var(--busy-bar);
		overflow: hidden;
		background: var(--busy-lagoon);
		color: var(--palette-text-inverse);
	}
	.hero > img {
		position: absolute;
		inset: 0;
		inline-size: 100%;
		block-size: 100%;
		object-fit: cover;
	}
	.top {
		position: relative;
		padding-block-end: 60px;
		background: linear-gradient(to bottom, rgb(0 0 0 / 0.66), rgb(0 0 0 / 0.58) 70%, rgb(0 0 0 / 0));
	}
	.top :global([data-part='header']) {
		border: 0;
		background: transparent;
	}
	.title {
		position: relative;
		padding: 120px 20px 32px;
		background: linear-gradient(to top, rgb(0 0 0 / 0.82), rgb(0 0 0 / 0.6) 70%, rgb(0 0 0 / 0));
		text-align: center;
	}
	.bare .top,
	.bare .title {
		background: none;
	}
	.title h1 {
		margin: 0;
		font: 300 52px / 56px var(--busy-serif);
		letter-spacing: -0.01em;
		overflow-wrap: anywhere;
	}
	.tagline {
		margin-block-start: 12px;
		font: 300 20px / 28px var(--busy-serif);
	}
	.meta {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 6px;
		margin-block-start: 16px;
		font: var(--font-label);
	}
	.meta a {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
		color: inherit;
	}

	.book {
		position: fixed;
		z-index: 3;
		inset-inline: 0;
		inset-block-end: 0;
		box-sizing: border-box;
		block-size: var(--busy-bar);
		display: flex;
		align-items: center;
		gap: 8px;
		padding-inline: 12px;
		border-block: 1px solid var(--color-border);
		background: var(--color-surface);
	}
	.call,
	.compact {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-block-size: 48px;
		min-inline-size: var(--control-height);
		color: var(--color-text);
		font: var(--font-input);
		white-space: nowrap;
		text-decoration: none;
	}
	.compact {
		padding-inline: 12px;
		border: 1px solid var(--palette-border-strong);
		border-radius: 4px;
		background: var(--color-surface);
	}
	.field,
	.from,
	.wide {
		display: none;
	}
	.go {
		flex: 1;
		display: flex;
		min-inline-size: 0;
	}
	.go :global(.button) {
		flex: 1;
		min-block-size: 48px;
		padding-inline: 8px;
		white-space: normal;
	}
	.label {
		display: block;
		color: var(--color-text-muted);
		font: var(--font-label);
	}
	.visually-hidden {
		position: absolute;
		inline-size: var(--size-hidden);
		block-size: var(--size-hidden);
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}

	.contents {
		padding: 56px 20px 40px;
		background: var(--busy-lagoon);
		color: var(--palette-text-inverse);
	}
	.mark {
		display: flex;
		justify-content: center;
		color: var(--busy-on-lagoon);
	}
	.contents ul {
		max-inline-size: 880px;
		margin: 24px auto 0;
	}
	.contents a {
		display: flex;
		align-items: center;
		gap: 14px;
		min-block-size: 52px;
		color: inherit;
		font: 300 30px / 40px var(--busy-serif);
		text-decoration: none;
	}
	.rule {
		flex: 1;
		block-size: 1px;
		background: var(--busy-rule-on-lagoon);
	}
	.count {
		color: var(--busy-on-lagoon);
		font-size: 24px;
	}
	.contents dl {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 24px 20px;
		max-inline-size: 1200px;
		margin: 32px auto 0;
		padding-block-start: 28px;
		border-block-start: 1px solid var(--busy-rule-on-lagoon);
	}
	.contents dt {
		color: var(--busy-on-lagoon);
		font: var(--font-label);
	}
	.contents dd {
		margin-block-start: 4px;
		overflow-wrap: anywhere;
	}

	.band {
		padding: 56px 12px;
	}
	.band > h2,
	.band > p,
	.pair h2 {
		font: 300 30px / 38px var(--busy-serif);
	}
	.band > p {
		margin-block-start: 8px;
		font: var(--font-body);
	}
	.notices {
		margin-block-start: 8px;
	}
	.white {
		background: var(--color-surface);
	}
	.lagoon {
		background: var(--busy-lagoon);
		color: var(--palette-text-inverse);
	}
	.rooms {
		display: flex;
		flex-direction: column;
		gap: 24px;
		margin-block-start: 24px;
	}
	.about {
		padding-inline: 20px;
		text-align: center;
	}
	.about :global(.lead),
	.about :global(.lead + .muted) {
		display: none;
	}
	.about :global(.text) {
		max-inline-size: 720px;
		margin: 24px auto 0;
		font: 300 22px / 34px var(--busy-serif);
	}
	.gallery {
		display: grid;
		gap: 40px;
		align-items: start;
		margin-block-start: 40px;
	}
	.gallery button {
		display: block;
		inline-size: 100%;
		padding: 0;
		border: 0;
		background: none;
		cursor: pointer;
	}
	.gallery img {
		display: block;
		inline-size: 100%;
		aspect-ratio: 4 / 3;
		object-fit: cover;
		border-radius: 4px;
	}
	figcaption {
		margin-block-start: 12px;
		color: var(--busy-on-lagoon);
		font: var(--font-label);
	}
	.amenities :global(h3),
	.reviews :global(h3) {
		font: var(--font-heading);
	}
	.amenities :global(ul) {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 260px), 1fr));
		column-gap: 48px;
		margin-block-start: 32px;
	}
	.amenities :global(li) {
		padding: 20px 0;
		border: 0;
		border-block-start: 1px solid var(--palette-border-strong);
		border-radius: 0;
		font: 300 24px / 32px var(--busy-serif);
	}
	.reviews :global(h3 + p) {
		margin-block: 24px;
		color: var(--color-text-muted);
	}
	.reviews :global(h3 + p strong) {
		margin-inline-end: 8px;
		color: var(--busy-lagoon);
		font: 300 56px / 1.2 var(--busy-serif);
	}
	.reviews :global(ul) {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 420px), 1fr));
		column-gap: 80px;
	}
	.reviews :global(li) {
		display: flex;
		flex-direction: column;
		gap: 8px;
		padding-block: 32px;
		border-block-start: 1px solid var(--color-border);
	}
	.reviews :global(li > .text:not(.muted)) {
		order: -1;
		font: 300 26px / 38px var(--busy-serif);
	}
	.reviews :global(li > .text.muted) {
		padding-inline-start: 16px;
		border-inline-start: 2px solid var(--busy-lagoon);
	}
	.pair {
		display: grid;
		gap: 56px;
		padding-inline: 16px;
	}
	.address {
		margin-block-start: 24px;
		font: 300 36px / 44px var(--busy-serif);
		overflow-wrap: anywhere;
	}
	.ruled {
		margin-block-start: 24px;
	}
	.ruled div {
		padding-block: 16px;
		border-block-start: 1px solid var(--palette-border-strong);
	}
	.ruled dt {
		color: var(--color-text-muted);
		font: var(--font-label);
	}
	.ruled dd {
		margin-block-start: 2px;
		white-space: pre-line;
	}
	.ruled a {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
		color: var(--color-action-ink);
	}

	.end {
		background: var(--busy-lagoon);
		color: var(--palette-text-inverse);
		text-align: center;
	}
	.sign {
		display: grid;
		gap: 32px;
		align-items: center;
		justify-items: center;
		padding: 56px 16px 32px;
		font: 300 24px / 34px var(--busy-serif);
		overflow-wrap: anywhere;
	}
	.sign a {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
		color: inherit;
		text-decoration: none;
	}
	.sign > div {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 12px;
		order: -1;
	}
	.end :global(.legal) {
		align-items: center;
		border-color: var(--busy-rule-on-lagoon);
		color: var(--busy-on-lagoon);
	}
	.end :global(.legal a) {
		color: var(--palette-text-inverse);
	}

	@media (min-width: 640px) {
		.title {
			padding-block-end: 52px;
		}
		.title h1 {
			font-size: clamp(56px, 8.4vw, 120px);
			line-height: 1.05;
		}
		.tagline {
			font-size: 28px;
			line-height: 36px;
		}
		.meta {
			flex-direction: row;
			justify-content: center;
			gap: 20px;
			font-size: 16px;
		}
		.contents {
			padding: 96px 40px 72px;
		}
		.contents a {
			gap: 28px;
			font-size: 48px;
			line-height: 72px;
		}
		.count {
			font-size: 36px;
		}
		.contents dl {
			grid-template-columns: repeat(4, 1fr);
			margin-block-start: 56px;
		}
		.band {
			padding: 96px 40px;
		}
		.band > h2,
		.pair h2,
		.amenities :global(h3),
		.reviews :global(h3) {
			font-size: 44px;
			line-height: 52px;
		}
		.pair {
			grid-template-columns: 1fr 1fr;
			gap: 80px;
		}
		.sign {
			grid-template-columns: 1fr auto 1fr;
			gap: 80px;
			padding: 96px 40px 56px;
		}
		.sign > div {
			order: 0;
		}
		.sign > p:first-child {
			justify-self: end;
			text-align: end;
		}
		.sign > p:last-child {
			justify-self: start;
		}
	}
	@media (min-width: 1024px) {
		.book {
			gap: 32px;
			padding-inline: clamp(24px, 8vw, 120px);
		}
		.call,
		.compact,
		.narrow {
			display: none;
		}
		.wide {
			display: inline;
		}
		.field {
			display: block;
			min-block-size: 56px;
			padding: 0;
			padding-inline-end: 28px;
			border: 0;
			border-inline-end: 1px solid var(--color-border);
			background: transparent;
			color: var(--color-text);
			font: 500 22px / 30px var(--busy-serif);
			text-align: start;
			cursor: pointer;
		}
		.from {
			display: block;
			margin-inline-start: auto;
			font: 500 24px / 36px var(--busy-serif);
			text-align: end;
		}
		.go {
			flex: none;
		}
		.go :global(.button) {
			min-block-size: 56px;
			padding-inline: 40px;
		}
		.band {
			padding-inline: clamp(40px, 8vw, 120px);
		}
		.gallery {
			grid-template-columns: 740fr 420fr;
		}
		.gallery li:nth-child(even) {
			margin-block-start: 80px;
		}
		.gallery img {
			aspect-ratio: 740 / 640;
		}
		.gallery li:nth-child(even) img {
			aspect-ratio: 420 / 680;
		}
		.amenities :global(ul) {
			grid-template-columns: repeat(3, 1fr);
		}
	}
	.find {
		max-inline-size: 72rem;
		margin-inline: auto;
		padding: var(--space-8) var(--space-4);
	}
</style>
