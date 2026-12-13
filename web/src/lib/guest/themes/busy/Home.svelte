<script lang="ts">
	import AboutBottom from '#lib/guest/parts/about/AboutBottom.svelte';
	import Button from '#lib/ui/Button.svelte';
	import GuestFooter from '../../GuestFooter.svelte';
	import PhotoViewer from '../../PhotoViewer.svelte';
	import Description from '../../parts/about/Description.svelte';
	import Notices from '../../parts/Notices.svelte';
	import Reviews from '../../parts/about/Reviews.svelte';
	import Times from '../../parts/about/Times.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import { ruleLines } from '../../cancellation.ts';
	import { offered } from '../../locale.ts';
	import { photoSet, photoSrc } from '../../photos.ts';
	import Crest from './Crest.svelte';
	import { day, party, range } from './dates.ts';
	import Header from './Header.svelte';
	import Room from './Room.svelte';
	import DateSheet from '../../parts/DateSheet.svelte';
	import { scrollToRooms } from '../../scrollToRooms.ts';

	let { b }: { b: Booking } = $props();
	let open = $state(false);
	let viewing = $state<number | null>(null);
	let active = $state('rooms');
	let moreAmenities = $state(false);

	const info = $derived(b.info);
	const amenities = $derived(moreAmenities ? info.site.amenities : info.site.amenities.slice(0, 8));
	const phone = $derived(info.legal.phone);
	const tel = $derived(`tel:${phone.replace(/[^+\d]/g, '')}`);
	const address = $derived(info.address || info.legal.address);
	const cover = $derived(info.site.photos.find((p) => p.cover));
	const photos = $derived(info.site.photos.filter((p) => !p.cover));
	// The mosaic shows the cover first, then the others in order.
	const all = $derived(cover ? [cover, ...photos] : photos);
	const from = $derived(Math.min(...b.cards.flatMap((c) => (c.from === null ? [] : [c.from]))));
	const priced = $derived(Number.isFinite(from) ? b.t('guest.roomsFrom', { amount: b.money(from) }) : '');
	const rating = $derived(info.reviews.count > 0 ? b.t('guest.reviewRating', { rating: info.reviews.average }) : '');
	const payments = $derived(info.payments.map((k) => b.t(`guest.pay.${k}`)).join(b.t('guest.comma')));
	const rules = $derived(ruleLines(info.ratePlans.filter((p) => !p.monthly), b.t));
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
	// A count, not native names: those would download each script's font.
	const facts = $derived(
		[
			['guest.checkinLabel', info.checkIn],
			['guest.paying', payments],
			['guest.language', b.t('guest.languages', { count: offered().length })],
			['guest.phone', phone]
		].filter(([, text]) => text)
	);

	const toRooms = () => void scrollToRooms();
	async function search() {
		await b.search();
		toRooms();
	}
	function show() {
		if (b.nights < 1) open = true;
		else if (b.searched) toRooms();
		else search();
	}

	let strip = $state<HTMLElement>();
	// The tab for the section being read gets aria-current, and the strip scrolls itself (not the page) to show it.
	function track() {
		const mark = contents.map(([id]) => [id, document.getElementById(id)?.getBoundingClientRect().top ?? Infinity] as const);
		active = mark.filter(([, top]) => top <= 120).sort((a, c) => c[1] - a[1])[0]?.[0] ?? contents[0]?.[0] ?? '';
		const tab = strip?.querySelector<HTMLElement>('[aria-current="location"]');
		if (tab && strip) strip.scrollLeft = tab.offsetLeft - (strip.clientWidth - tab.offsetWidth) / 2;
	}
</script>

<svelte:window onscroll={track} />

<div class="busy">
	<Header {b} />
	<section class="mosaic n{Math.min(all.length, 3)}" class:bare={!all.length} id="photos" aria-label={info.name}>
		{#each all.slice(0, 5) as photo, i (photo.id)}
			<button type="button" class="m{i}" aria-label={b.t('guest.openPhoto', { n: i + 1 }) + (i === 2 && all.length > 3 ? `, +${all.length - 3}` : '')} onclick={() => (viewing = i)}>
				<img src={photoSrc(b.slug, photo.id, 800)} srcset={photoSet(b.slug, photo.id)} sizes="(min-width: 744px) 400px, 100vw" alt={photo.caption} fetchpriority={i === 0 ? 'high' : 'auto'} />
				{#if i === 2 && all.length > 3}<span class="more">+{all.length - 3}</span>{/if}
			</button>
		{:else}
			<span class="lagoon-block"><Crest {b} size={56} /></span>
		{/each}
	</section>
	<DateSheet {b} bind:open onsearch={search} />

	<div class="layout">
		<section class="title" aria-label={b.t('guest.theHotel')}>
			<div class="line">
				<h1>{info.name}</h1>
				{#if rating}<a class="pill" href="#reviews">{rating}</a>{/if}
			</div>
			{#if address}<p class="meta">{address}</p>{/if}
		</section>
		<aside class="side">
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
					{#if priced}<span class="label">{b.t('guest.nights', { count: b.nights })} {b.t('guest.withTaxes')}</span><bdi>{priced}</bdi>{/if}
				</p>
				<span class="go">
					<Button disabled={b.busy} onclick={show}><span class="wide">{b.t('guest.search')}</span><span class="narrow">{priced || b.t('guest.search')}</span></Button>
				</span>
			</section>
			{#if facts.length}
				<section class="band white side-good">
					<h2>{b.t('guest.goodToKnow')}</h2>
					<dl>
						{#each facts as [key, text] (key)}<div><dt>{b.t(key)}</dt><dd><bdi>{text}</bdi></dd></div>{/each}
					</dl>
				</section>
			{/if}
		</aside>
		{#if contents.length}
			<nav class="contents" data-part="contents" aria-label={b.t('guest.contents')} bind:this={strip}>
				{#each contents as [id, key, count] (id)}
					<a href="#{id}" aria-current={active === id ? 'location' : undefined}><span>{b.t(key)}</span><span class="count">{count}</span></a>
				{/each}
			</nav>
		{/if}
		<main id="main">
			<section id="rooms" class="band">
				<h2>{b.t('guest.rooms')}</h2>
				{#if b.seller}
					<p><strong>{b.t('guest.sellerPrice', { name: info.sellerName })}</strong> <span class="muted">{b.t('guest.sellerNote')}</span></p>
				{/if}
				<div class="notices"><Times {b} /><Notices {b} /></div>
				{#if b.busy && b.searched}<p role="status">{b.t('guest.loadingRooms')}</p>{/if}
				<ul class="rooms" data-part="rooms">
					{#each b.cards as card (card.type.id)}<Room {b} {card} />{/each}
				</ul>
			</section>

			<div>
			{#if facts.length}
				<section class="band white good" id="good">
					<h2>{b.t('guest.goodToKnow')}</h2>
					<dl>
						{#each facts as [key, text] (key)}<div><dt>{b.t(key)}</dt><dd><bdi>{text}</bdi></dd></div>{/each}
					</dl>
				</section>
			{/if}
			{#if b.siteText('description')}<section class="band white about"><Description {b} /></section>{/if}

			{#if info.site.amenities.length}
			<section id="amenities" class="band">
				<h2>{b.t('guest.amenities')}</h2>
				<ul data-part="amenity-chips">
					{#each amenities as a (a)}<li>{b.t(`amenity.${a}`)}</li>{/each}
				</ul>
				{#if info.site.amenities.length > 8}
					<button type="button" class="more-chips" data-part="amenities-more" aria-expanded={moreAmenities} onclick={() => (moreAmenities = !moreAmenities)}>{moreAmenities ? b.t('guest.close') : `${b.t('guest.seeMore')} (+${info.site.amenities.length - 8})`}</button>
				{/if}
			</section>
		{/if}
			{#if info.reviews.count > 0}<section id="reviews" class="band white reviews"><Reviews {b} /></section>{/if}

			<div id="policies"><AboutBottom {b} /></div>
			<div class="see-again"><Button href="#rooms">{b.t('guest.seeRooms')}</Button></div>
			</div>
		</main>
	</div>

	{#if viewing !== null}
		<PhotoViewer photos={all.map((p) => ({ src: photoSrc(b.slug, p.id), caption: p.caption }))} start={viewing} t={b.t} onclose={() => (viewing = null)} />
	{/if}

	<div class="end">
		<section class="sign" aria-label={b.t('guest.contact')}>
			<p>{#if address}<bdi>{address}</bdi>{/if}</p>
			<div><Crest {b} size={80} /><p>{info.name}</p></div>
			<p>{#if phone}<bdi dir="ltr"><a href={tel}>{phone}</a></bdi>{/if}</p>
		</section>
		<GuestFooter legal={info.legal} slug={b.slug} name={info.name} credit={b.info.site.photos.length > 0} t={b.t} />
	</div>
</div>

<style>
	.see-again {
		margin-block-end: var(--space-6);
		position: sticky;
		inset-block-end: var(--space-3);
		z-index: 4;
		display: flex;
		justify-content: center;
	}
	@media (min-width: 1024px) {
		.see-again {
			display: none;
		}
	}
	h1,
	h2,
	p,
	dl,
	dd {
		margin: 0;
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	/* Header (56), photo mosaic (220), title row (104), book bar (64), tab strip (44): all in the flow, none fixed. */
	.mosaic {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 148px;
		grid-template-rows: 106px 106px;
		gap: 8px;
		block-size: 220px;
		background: var(--busy-lagoon);
	}
	.mosaic button {
		display: block;
		position: relative;
		inline-size: 100%;
		block-size: 100%;
		padding: 0;
		border: 0;
		background: none;
		cursor: pointer;
		overflow: hidden;
	}
	.mosaic img {
		display: block;
		inline-size: 100%;
		block-size: 100%;
		object-fit: cover;
	}
	.m0 {
		grid-row: 1 / 3;
	}
	.n1 {
		grid-template-columns: minmax(0, 1fr);
	}
	.n2 .m1 {
		grid-row: 1 / 3;
	}
	/* Phones show the cover and two thumbs; the other two wait for wider screens. */
	.m3,
	.m4 {
		display: none !important;
	}
	.more {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		background: rgb(0 0 0 / 0.5);
		color: var(--palette-text-inverse);
		font: var(--font-body-strong);
	}
	.bare {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		place-items: center;
	}
	.lagoon-block {
		color: var(--busy-on-lagoon);
	}
	.title {
		display: flex;
		flex-direction: column;
		gap: 8px;
		padding: 16px;
		background: var(--color-surface);
	}
	.line {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
	}
	h1 {
		font: 600 24px / 31px var(--busy-sans);
		color: var(--busy-lagoon);
		overflow-wrap: anywhere;
	}
	.pill {
		display: inline-flex;
		align-items: center;
		min-block-size: 44px;
		padding-inline: 12px;
		border-radius: 4px;
		background: var(--busy-lagoon);
		color: var(--palette-text-inverse);
		font: var(--font-label);
		text-decoration: none;
	}
	.meta {
		font: var(--font-label);
		color: var(--color-text-muted);
	}
	.book {
		display: flex;
		align-items: center;
		gap: 8px;
		box-sizing: border-box;
		block-size: 64px;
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
	/* Only this strip sticks to the top. It scrolls inside its own box, and every label stays whole. */
	.contents {
		position: sticky;
		inset-block-start: 0;
		z-index: 3;
		display: flex;
		overflow-x: auto;
		scroll-snap-type: x proximity;
		block-size: 44px;
		background: var(--color-surface);
		border-block-end: 1px solid var(--color-border);
		scrollbar-width: none;
	}
	.contents a {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		flex: none;
		min-block-size: 44px;
		padding-inline: 16px;
		box-sizing: border-box;
		scroll-snap-align: center;
		color: var(--color-text);
		font: var(--font-label);
		white-space: nowrap;
		text-decoration: none;
		border-block-end: 3px solid transparent;
	}
	.contents a[aria-current='location'] {
		border-block-end-color: var(--busy-lagoon);
		color: var(--busy-lagoon);
		font: var(--font-body-strong);
	}
	.count {
		color: var(--color-text-muted);
	}
	/* a phone has room for the five names, not their counts too */
	@media (max-width: 639px) {
		.contents a {
			padding-inline: 8px;
		}
		.contents .count {
			display: none;
		}
	}
	.band {
		padding: 8px 16px 16px;
	}
	.band > h2,
	.band > :global(h3) {
		font: var(--font-heading);
		min-block-size: 56px;
		display: flex;
		align-items: center;
	}
	.band > p {
		margin-block-start: 4px;
		font: var(--font-body);
	}
	.white {
		background: var(--color-surface);
	}
	.notices {
		margin-block-start: 8px;
	}
	.rooms {
		display: flex;
		flex-direction: column;
		gap: 12px;
		margin-block-start: 12px;
	}
	dl {
		display: grid;
		gap: 0;
	}
	dl div {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		padding-block: 12px;
		border-block-start: 1px solid var(--color-border);
		font: var(--font-body);
	}
	dt {
		color: var(--color-text-muted);
	}
	dd {
		text-align: end;
		overflow-wrap: anywhere;
	}
	.about {
		padding-inline: 16px;
	}
	.about :global(.lead + .muted) {
		display: none;
	}
	.about :global(.text) {
		font: var(--font-body);
	}
	.amenities :global(h3),
	.reviews :global(h3) {
		font: var(--font-heading);
	}
	.amenities :global(ul) {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		margin-block-start: 8px;
	}
	.amenities :global(li) {
		padding: 8px 12px;
		border: 1px solid var(--palette-border-strong);
		border-radius: 4px;
		font: var(--font-label);
	}
	.reviews :global(h3 + p) {
		margin-block: 8px;
		color: var(--color-text-muted);
	}
	.reviews :global(h3 + p strong) {
		margin-inline-end: 8px;
		color: var(--busy-lagoon);
		font: 600 40px / 1.2 var(--busy-sans);
	}
	.reviews :global(ul) {
		display: grid;
		gap: 12px;
	}
	.reviews :global(li) {
		display: flex;
		flex-direction: column;
		gap: 8px;
		padding-block: 12px;
		border-block-start: 1px solid var(--color-border);
	}
	.reviews :global(li > .text:not(.muted)) {
		font: var(--font-body-strong);
	}
	.busy {
		--bottom-heading: var(--font-heading);
	}
	.end {
		background: var(--busy-lagoon);
		color: var(--palette-text-inverse);
		text-align: center;
	}
	.sign {
		display: grid;
		gap: 16px;
		align-items: center;
		justify-items: center;
		padding: 24px 16px;
		font: var(--font-body-strong);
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
	@media (min-width: 744px) {
		.mosaic {
			grid-template-columns: 2fr 1fr 1fr;
			block-size: 340px;
			grid-template-rows: 166px 166px;
		}
		.m3,
		.m4 {
			display: block !important;
		}
		.n3 {
			grid-template-columns: 2fr 1fr;
		}
		.n3 .m1,
		.n3 .m2 {
			grid-column: 2;
		}
		.n2 .m1 {
			grid-row: 1 / 3;
			grid-column: 2 / 4;
		}
		.n1 {
			grid-template-columns: minmax(0, 1fr);
		}
		.title {
			padding-inline: 40px;
		}
		.book {
			padding-inline: 40px;
		}
		.field,
		.from,
		.wide {
			display: block;
		}
		.compact,
		.narrow {
			display: none;
		}
		.field {
			min-block-size: 48px;
			padding: 0 12px;
			border: 1px solid var(--palette-border-strong);
			border-radius: 4px;
			background: var(--color-surface);
			color: var(--color-text);
			font: var(--font-input);
			text-align: start;
			cursor: pointer;
		}
		.from {
			margin-inline-start: auto;
			text-align: end;
		}
		.go {
			flex: none;
		}
		.go :global(.button) {
			padding-inline: 32px;
		}
		.band,
		.contents {
			padding-inline: 40px;
		}
		.contents {
			padding: 0 40px;
		}
		.sign {
			grid-template-columns: 1fr auto 1fr;
		}
		.sign > p:first-child {
			justify-self: end;
			text-align: end;
		}
		.sign > p:last-child {
			justify-self: start;
		}
		.sign > div {
			order: 0;
		}
	}
	@media (min-width: 1280px) {
		.mosaic,
		.layout {
			max-inline-size: 1160px;
		}
		.layout {
			grid-template-columns: minmax(0, 800px) 320px;
		}
	}

	@media (max-height: 500px) {
		.contents {
			position: static;
		}
	}
	.layout {
		display: flex;
		flex-direction: column;
	}
	.side {
		display: contents;
	}
	.title {
		order: 1;
	}
	.book {
		order: 2;
	}
	.contents {
		order: 3;
	}
	#main {
		order: 4;
	}
	.side-good {
		display: none;
	}
	#amenities ul {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		margin-block-start: 8px;
	}
	#amenities li,
	.more-chips {
		display: inline-flex;
		align-items: center;
		min-block-size: 44px;
		padding-inline: 12px;
		box-sizing: border-box;
		border: 1px solid var(--palette-border-strong);
		border-radius: 4px;
		background: var(--color-surface);
		font: var(--font-label);
	}
	.more-chips {
		margin-block-start: 8px;
		color: var(--color-action-ink);
		cursor: pointer;
	}
	/* One recent quote shows; the average and the count above it say the rest. */
	.reviews :global(ul li:nth-child(n + 2)) {
		display: none;
	}
	@media (min-width: 744px) and (max-width: 1023px) {
		.call,
		.from {
			display: none;
		}
		.field {
			white-space: nowrap;
		}
	}

	@media (min-width: 1024px) {
		.mosaic,
		.layout {
			max-inline-size: 984px;
			margin-inline: auto;
		}
		.layout {
			display: grid;
			grid-template-columns: minmax(0, 664px) 280px;
			grid-template-areas: 'title side' 'tabs side' 'main side';
			column-gap: 40px;
			align-items: start;
		}
		.title {
			grid-area: title;
		}
		.contents {
			grid-area: tabs;
		}
		#main {
			grid-area: main;
			min-inline-size: 0;
		}
		.side {
			display: flex;
			flex-direction: column;
			grid-area: side;
			position: sticky;
			inset-block-start: 16px;
			gap: 16px;
			margin-block-start: 16px;
		}
		.side .book {
			flex-direction: column;
			align-items: stretch;
			block-size: auto;
			padding: 16px;
			border: 1px solid var(--color-border);
			border-radius: 4px;
		}
		.side .field,
		.side .from {
			text-align: start;
			margin: 0;
		}
		.side .go {
			flex: none;
		}
		.side .go :global(.button) {
			inline-size: 100%;
		}
		.side-good {
			display: block;
			border: 1px solid var(--color-border);
			border-radius: 4px;
		}
		.good {
			display: none;
		}
	}
	@media (max-height: 500px) {
		.side {
			position: static;
		}
	}
</style>
