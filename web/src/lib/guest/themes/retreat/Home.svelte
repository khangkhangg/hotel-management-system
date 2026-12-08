<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';
		import GuestFooter from '../../GuestFooter.svelte';
	import { AboutBottom, Amenities, Gallery } from '../../parts/AboutParts.svelte';
	import Notices from '../../parts/Notices.svelte';
	import Times from '../../parts/about/Times.svelte';
	import { photoSet, photoSrc } from '../../photos.ts';
	import { threeLines } from './lines.ts';
	import Reviews from './Reviews.svelte';
	import Room from './Room.svelte';
	import Sheet from './Sheet.svelte';
	import Top from './Top.svelte';

	let { b }: { b: Booking } = $props();
	const site = $derived(b.info.site);
	const cover = $derived(site.photos.find((p) => p.cover) ?? site.photos[0]);
	const pair = $derived(site.photos.filter((p) => p !== cover).slice(0, 2));
	const description = $derived(b.siteText('description'));
	const tagline = $derived(b.siteText('tagline') || b.info.name);
	const length = $derived([...tagline].length);
	const from = $derived(Math.min(...b.cards.flatMap((c) => c.from ?? [])));
	const sections = $derived<[string, string][]>([
		['#rooms', 'guest.rooms'],
		...(description || pair.length ? [['#hotel', 'guest.theHotel'] as [string, string]] : [])
	]);
	const format = (iso: string, options: Intl.DateTimeFormatOptions) =>
		iso ? new Intl.DateTimeFormat(b.locale, { ...options, timeZone: 'UTC' }).format(new Date(`${iso}T00:00:00Z`)) : '';
	const day = (iso: string) => format(iso, { weekday: 'short', day: 'numeric', month: 'short' });
	const short = (iso: string) => format(iso, { day: 'numeric', month: 'short' });
	const dock = $derived([
		['guest.arrive', day(b.from)],
		['guest.leave', day(b.to)],
		['guest.guests', `${b.t('guest.adults')} ${b.adults}${b.nChildren ? `, ${b.t('guest.children')} ${b.children}` : ''}`]
	]);
	let sheet = $state(false);

	function seeRooms() {
		if (!Number.isFinite(from)) sheet = true;
		else document.getElementById('rooms')?.scrollIntoView();
	}
</script>

{#snippet water()}
	<svg class="water" viewBox="0 0 1600 120" preserveAspectRatio="none" aria-hidden="true">
		{#each [10, 32, 54, 76, 98] as y (y)}<path d={`M0 ${y} q200 -16 400 0 t400 0 t400 0 t400 0`} />{/each}
	</svg>
{/snippet}

<Top {b} {sections} />

<section class="intro" aria-label={b.info.name}>
	<p class="headline" data-part="headline" data-size={length <= 40 ? '104' : length <= 75 ? '76' : '56'} dir="auto">
		{#each threeLines(tagline) as line, i (i)}<span>{line + ' '}</span>{/each}
	</p>
	{#if b.note('tagline')}<p class="muted machine">{b.note('tagline')}</p>{/if}
<section class="dock" data-part="dock" aria-label={b.t('guest.step.book')}>
	<div class="pill">
		{#each dock as [label, value] (label)}
			<button type="button" class="point" onclick={() => (sheet = true)}><span>{b.t(label)}</span> <bdi>{value}</bdi></button>
		{/each}
		<button type="button" class="summary" onclick={() => (sheet = true)}>
			<strong><bdi>{short(b.from)}</bdi> – <bdi>{short(b.to)}</bdi></strong>
			{#if Number.isFinite(from)}<span>{b.t('guest.roomsFrom', { amount: b.money(from) })}</span>{/if}
		</button>
		{#if Number.isFinite(from)}<p class="from">{b.t('guest.roomsFrom', { amount: b.money(from) })}</p>{/if}
		<button type="button" class="see" onclick={seeRooms}>{b.t('guest.seeRooms')}</button>
	</div>
</section>
	<div class="ledge" class:notched={b.info.checkIn || b.info.address}>
		{#if b.info.checkIn}<div><strong>{b.t('guest.checkinLabel')}</strong><p>{b.info.checkIn}</p></div>{/if}
		{#if b.info.address}<div class="find"><strong>{b.t('guest.findUs')}</strong><p dir="auto">{b.info.address}</p></div>{/if}
	</div>
	<div class="cover" class:notched={b.info.checkIn || b.info.address} class:bare={!cover}>
		{#if cover}<img src={photoSrc(b.slug, cover.id, 1600)} srcset={photoSet(b.slug, cover.id)} sizes="100vw" alt={cover.caption} fetchpriority="high" />{/if}
	</div>
</section>

<main id="main">
	<div class="notices">
		{#if b.seller}<p><strong>{b.t('guest.sellerPrice', { name: b.info.sellerName })}</strong> {b.t('guest.sellerNote')}</p>{/if}
		<Times {b} /><Notices {b} />
		{#if b.busy && !b.searched}<p aria-busy="true">{b.t('guest.loadingRooms')}</p>{/if}
	</div>

	<button type="button" class="chip" onclick={() => (sheet = true)}>{short(b.from)} – {short(b.to)}, {dock[2][1]}, {b.t('guest.change')}</button>
	<ul id="rooms" class="rooms" data-part="rooms">
		{#each b.cards as card (card.type.id)}
			<Room {b} {card} />
		{/each}
	</ul>

	{#if description || pair.length}
		<section id="hotel" class="hotel">
			<div class="words">
				<h2>{b.t('guest.theHotel')}<em>{b.info.name}</em></h2>
				{#each description.split(/\n+/).filter(Boolean) as paragraph, i (i)}<p dir="auto">{paragraph}</p>{/each}
				{#if b.note('description')}<p>{b.note('description')}</p>{/if}
			</div>
			{#if pair.length}
				<div class="pair">
					{#each pair as photo (photo.id)}
						<img src={photoSrc(b.slug, photo.id, 800)} alt={photo.caption} loading="lazy" />
					{/each}
				</div>
			{/if}
			{@render water()}
		</section>
	{/if}

	{#if site.photos.length}<div class="gallery"><Gallery {b} /></div>{/if}
	{#if site.amenities.length}<section class="amenities"><Amenities {b} /></section>{/if}
	{#if b.info.reviews.count}<Reviews {b} />{/if}
	<AboutBottom {b} />
</main>

<section class="foot" data-part="foot" aria-label={b.t('guest.theHotel')}>
	<p class="name" dir="auto">{b.info.name}</p>
	<GuestFooter legal={b.info.legal} slug={b.slug} name={b.info.name} manage credit={b.info.site.photos.length > 0} t={b.t} />
	{@render water()}
</section>


{#if sheet}<Sheet {b} onclose={() => (sheet = false)} />{/if}

<style>
	/* Headline, dock, ledge and cover. Everything below 744px is one column in flow. */
	.headline {
		display: flex;
		flex-direction: column;
		padding: 16px 16px 0;
		font: 500 36px/1 var(--retreat-display);
		overflow-wrap: anywhere;
	}
	.headline[data-size='76'] { font-size: 32px; }
	.headline[data-size='56'] { font-size: 28px; }
	.headline span:nth-child(2) { font-style: italic; }
	@media (min-width: 360px) {
		.headline { font-size: 44px; }
		.headline[data-size='76'] { font-size: 38px; }
		.headline[data-size='56'] { font-size: 32px; }
	}
	.machine { padding-inline: 16px; }
	.dock { padding: 16px 16px 0; }
	.ledge {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 8px;
		padding: 24px 16px 56px;
	}
	.ledge p { font: 500 20px/28px var(--retreat-display); overflow-wrap: anywhere; }
	.cover { aspect-ratio: 5 / 4; inline-size: 100%; background: var(--retreat-water); border-radius: var(--radius-md) var(--radius-md) 0 0; overflow: hidden; }
	.cover.bare { aspect-ratio: auto; block-size: 160px; }
	.cover img { display: block; inline-size: 100%; block-size: 100%; object-fit: cover; }
	/* The cover rises in a rounded tab between the 2 ledge columns. It is a shape only, two mask layers, never stretched. */
	@supports (mask-image: linear-gradient(#000, #000)) or (-webkit-mask-image: linear-gradient(#000, #000)) {
		.cover.notched {
			--tab: 40px;
			--tab-w: 96px;
			border-radius: 0;
			margin-block-start: calc(-1 * var(--tab));
			-webkit-mask: var(--tab-mask);
			mask: var(--tab-mask);
			--tab-img: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='96' height='40'%3E%3Cpath d='M0 40V16a16 16 0 0 1 16-16h64a16 16 0 0 1 16 16v24z'/%3E%3C/svg%3E");
			--tab-mask:
				linear-gradient(#000 0 0) 0 100% / 100% calc(100% - var(--tab)) no-repeat,
				var(--tab-img) 50% 0 / var(--tab-w) var(--tab) no-repeat;
		}
		@media (min-width: 360px) { .cover.notched { --tab-w: 160px; --tab-img: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='160' height='40'%3E%3Cpath d='M0 40V16a16 16 0 0 1 16-16h128a16 16 0 0 1 16 16v24z'/%3E%3C/svg%3E"); } }
	}

	/* Bands */
	.chip {
		display: block;
		min-block-size: 44px;
		margin: 16px;
		padding-inline: 20px;
		border: 1px solid var(--color-border);
		border-radius: 999px;
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-body);
		cursor: pointer;
	}
	.notices {
		max-inline-size: 640px;
		margin-inline: auto;
		padding: 0 16px;
	}
	.rooms {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.hotel {
		position: relative;
		overflow: hidden;
		padding: 48px 16px 56px;
		background: var(--color-text);
		color: var(--color-surface);
	}
	h2 {
		font: 500 38px/42px var(--retreat-display);
	}
	h2 em {
		display: block;
		overflow-wrap: anywhere;
	}
	.words {
		position: relative;
		z-index: 1;
	}
	.words p {
		margin-block-start: 20px;
	}
	.pair {
		position: relative;
		z-index: 1;
		display: flex;
		gap: 12px;
		overflow-x: auto;
		scroll-snap-type: x mandatory;
		scrollbar-width: none;
		margin-block-start: 32px;
	}
	.pair img {
		flex: none;
		inline-size: 78%;
		aspect-ratio: 4 / 3;
		object-fit: cover;
		border-radius: 32px;
		scroll-snap-align: center;
	}
	.pair img + img { border-radius: 50% 50% 32px 32px / 40% 40% 32px 32px; }
	.water {
		position: absolute;
		inset-block-end: 0;
		inset-inline-start: 0;
		inline-size: 200%;
		block-size: 100px;
		fill: none;
		stroke: var(--retreat-water);
		stroke-width: 1;
		opacity: 0.5;
		animation: drift 20s linear infinite;
	}
	.water path {
		vector-effect: non-scaling-stroke;
	}
	@keyframes drift {
		to {
			transform: translateX(-50%);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.water {
			animation: none;
		}
	}
	.amenities {
		padding: 48px 16px 0;
	}
	.gallery {
		padding: 48px 16px 0;
	}
	.amenities {
		text-align: center;
	}

	/* Bottom: facts, policies and Find us on one edge. */
	main {
		--bottom-heading: italic 500 40px/48px var(--retreat-display);
	}

	/* Footer */
	.foot {
		position: relative;
		overflow: hidden;
		padding: 40px 0 48px;
		background: var(--retreat-water);
	}
	.name,
	.foot :global(.legal) {
		padding-inline: max(16px, calc((100% - var(--page-width)) / 2 + 24px));
	}
	.name {
		font: 500 34px/40px var(--retreat-display);
		overflow-wrap: anywhere;
	}

	/* The dock sits in the page, under the headline. It never follows the guest down. */
	.pill {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		inline-size: 100%;
		max-inline-size: 640px;
		padding: 8px;
		border: 1px solid var(--color-border);
		border-radius: 999px;
		background: var(--color-surface);
	}
	.pill button {
		min-block-size: 48px;
		border: 0;
		background: none;
		color: var(--color-text);
		font: var(--font-body);
		text-align: start;
		cursor: pointer;
	}
	.point,
	.from { display: none; }
	.summary { display: flex; flex-direction: column; justify-content: center; padding-inline: 14px; }
	.pill .see {
		white-space: nowrap;
		min-block-size: 52px;
		padding-inline: 24px;
		border-radius: 999px;
		background: var(--color-action);
		color: var(--color-action-text);
		font: var(--font-control);
		text-align: center;
	}
	@media (min-width: 744px) {
		.headline { padding: 0 32px; font-size: 56px; }
		.headline[data-size='76'] { font-size: 48px; }
		.headline[data-size='56'] { font-size: 40px; }
		.machine, .dock { padding-inline: 32px; }
		.ledge { grid-template-columns: minmax(0, 1fr) auto; gap: 24px; padding: 32px 32px 56px; }
		.ledge p { font-size: 34px; line-height: 40px; }
		.find { grid-column: auto; text-align: end; }
		.cover { aspect-ratio: auto; block-size: 720px; }
		.cover.bare { block-size: 160px; }
		.cover.notched { --tab: 40px; }
		.summary { display: none; }
		.pill { inline-size: auto; padding-block: 10px; }
		.point { display: block; padding: 4px 24px; border-inline-end: 1px solid var(--color-border); }
		.point span { display: block; color: var(--color-text-muted); }
		.point bdi { font: 500 26px/32px var(--retreat-display); }
		.hotel { padding: 56px 32px 120px; }
		.name { font-size: 56px; line-height: 60px; }
	}
	@media (min-width: 1024px) {
		.pill { max-inline-size: 760px; }
		.from { display: block; padding-inline: 12px; white-space: nowrap; }
		.headline { font-size: 104px; }
		.headline[data-size='76'] { font-size: 76px; }
		.headline[data-size='56'] { font-size: 56px; }
		.headline span:nth-child(2) { padding-inline-start: 16%; }
		.ledge .find p { max-inline-size: 40ch; }
		.hotel { display: grid; grid-template-columns: 420px 1fr; gap: 100px; padding: 160px 120px 200px; }
		.pair { overflow: visible; gap: 0; align-items: flex-start; margin: 0; }
		.pair img { inline-size: 520px; max-inline-size: 66%; aspect-ratio: 4 / 5; }
		.pair img + img { inline-size: 400px; max-inline-size: 50%; margin: 320px 0 0; margin-inline-start: -100px; border: 8px solid var(--color-text); border-radius: 50%; box-sizing: border-box; }
		h2 { font-size: 64px; line-height: 68px; }
		.gallery, .amenities { padding: 128px 120px 0; }
		.foot { padding: 120px 0 160px; }
		.find { max-inline-size: 72rem; margin-inline: auto; padding: var(--space-8) var(--space-4); }
	}
</style>
