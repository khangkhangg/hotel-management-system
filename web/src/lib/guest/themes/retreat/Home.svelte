<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';
	import { cancellationTerms } from '../../cancellation.ts';
	import GuestFooter from '../../GuestFooter.svelte';
	import { Amenities, Gallery, Policies, Visit } from '../../parts/AboutParts.svelte';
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
	const phone = $derived(b.info.legal.phone);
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
	const plan = $derived(b.info.ratePlans[0]);
	const rule = $derived(plan && cancellationTerms(plan));
	const know = $derived(
		[
			['guest.cancelling', rule ? b.t(rule.key, rule.params) : ''],
			['guest.checkinLabel', b.info.checkIn ? b.t('guest.checkin.time', { time: b.info.checkIn }) : ''],
			['guest.paying', b.info.payments.map((k) => b.t(`guest.pay.${k}`)).join(', ')],
			['guest.taxes', b.info.legal.vatPercent ? b.t('guest.vatIncluded', { rate: b.info.legal.vatPercent }) : '']
		].filter(([, value]) => value)
	);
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

	<section class="know">
		<h2>{b.t('guest.goodToKnow')}</h2>
		<div class="rows">
			{#each know as [label, value] (label)}
				<div><h3>{b.t(label)}</h3><p>{value}</p></div>
			{/each}
			{#if phone}
				<div><h3>{b.t('guest.callUs')}</h3><p><a href={`tel:${phone.replace(/[^+\d]/g, '')}`}><bdi dir="ltr">{phone}</bdi></a></p></div>
			{/if}
			<Policies {b} />
		</div>
	</section>

	{#if site.photos.length}<div class="gallery"><Gallery {b} /></div>{/if}
	{#if site.amenities.length}<section class="amenities"><Amenities {b} /></section>{/if}
	{#if b.info.reviews.count}<Reviews {b} />{/if}
	<section class="find"><Visit {b} /></section>
</main>

<section class="foot" data-part="foot" aria-label={b.t('guest.theHotel')}>
	<p class="name" dir="auto">{b.info.name}</p>
	<a href={`/book/${b.slug}/manage`}>{b.t('guest.manage')}</a>
	<GuestFooter legal={b.info.legal} slug={b.slug} credit={b.info.site.photos.length > 0} t={b.t} />
	{@render water()}
</section>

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

{#if sheet}<Sheet {b} onclose={() => (sheet = false)} />{/if}

<style>
	/* Headline, ledge and cover */
	.headline {
		display: flex;
		flex-direction: column;
		padding: 16px 16px 0;
		font: 500 52px/1 var(--retreat-display);
		overflow-wrap: anywhere;
	}
	.headline[data-size='76'] {
		font-size: 44px;
	}
	.headline[data-size='56'] {
		font-size: 34px;
	}
	.headline span:nth-child(2) {
		padding-inline-start: 56px;
		font-style: italic;
	}
	.headline span:nth-child(3) {
		padding-inline-start: 24px;
	}
	.machine {
		padding-inline: 16px;
	}
	.ledge {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		/* As wide as the tab that rises between them. */
		gap: 100px;
		padding: 24px 16px 16px;
	}
	.ledge p {
		font: 500 20px/28px var(--retreat-display);
		overflow-wrap: anywhere;
	}
	.find {
		grid-column: 2;
		text-align: end;
	}
	.cover {
		aspect-ratio: 3 / 4;
		inline-size: 100%;
		background: var(--retreat-water);
	}
	.cover.bare {
		aspect-ratio: auto;
		block-size: 200px;
	}
	.cover img {
		display: block;
		inline-size: 100%;
		block-size: 100%;
		object-fit: cover;
	}
	/* The cover rises in a rounded tab between the 2 columns. */
	.cover.notched {
		--tab: 40px;
		margin-block-start: calc(-1 * var(--tab));
		mask:
			url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 100 40' preserveAspectRatio='none'%3E%3Cpath d='M0 40C8 40 10 36 10 30V12C10 4 16 0 24 0H76C84 0 90 4 90 12V30C90 36 92 40 100 40Z'/%3E%3C/svg%3E")
				top center / 100px var(--tab) no-repeat,
			linear-gradient(#000 0 0) bottom / 100% calc(100% - var(--tab) + 1px) no-repeat;
	}

	/* Bands */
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
		padding: 56px 16px 120px;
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
		flex-direction: column;
		margin-block-start: 32px;
	}
	.pair img {
		inline-size: 66%;
		aspect-ratio: 4 / 5;
		object-fit: cover;
		border-radius: 32px;
	}
	.pair img + img {
		align-self: flex-end;
		inline-size: 55%;
		margin-block-start: -48px;
		border: 8px solid var(--color-text);
		border-radius: 50%;
		box-sizing: border-box;
	}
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
	.know,
	.amenities {
		padding: 88px 16px 0;
	}
	.rows > div {
		padding-block: 20px;
		border-block-end: 1px solid var(--color-border);
	}
	.rows h3 {
		font: var(--font-control);
	}
	.rows p {
		font: 500 24px/30px var(--retreat-display);
	}
	.rows a {
		display: inline-flex;
		align-items: center;
		min-block-size: 44px;
		color: inherit;
	}
	.know h2 {
		margin-block-end: 24px;
	}
	.gallery {
		padding: 88px 16px 0;
	}
	.amenities {
		text-align: center;
	}

	/* Footer */
	.foot {
		position: relative;
		overflow: hidden;
		padding: 56px 16px 160px;
		background: var(--retreat-water);
	}
	.name {
		font: 500 56px/60px var(--retreat-display);
		overflow-wrap: anywhere;
	}
	.foot > a {
		position: relative;
		z-index: 1;
		display: inline-flex;
		align-items: center;
		min-block-size: 44px;
		font: var(--font-control);
		color: inherit;
	}

	/* The dock stays on screen. */
	.dock {
		position: fixed;
		inset-inline: 0;
		inset-block-end: 12px;
		z-index: 4;
		display: flex;
		justify-content: center;
		padding-inline: 12px;
		pointer-events: none;
	}
	.pill {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		inline-size: 100%;
		padding: 8px;
		border: 1px solid var(--color-border);
		border-radius: 999px;
		background: var(--color-surface);
		pointer-events: auto;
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
	.from {
		display: none;
	}
	.summary {
		display: flex;
		flex-direction: column;
		justify-content: center;
		padding-inline: 14px;
	}
	.pill .see {
		min-block-size: 52px;
		padding-inline: 24px;
		border-radius: 999px;
		background: var(--color-action);
		color: var(--color-action-text);
		font: var(--font-control);
		text-align: center;
	}
	@media (min-width: 744px) {
		.headline {
			padding: 0 32px;
			font-size: 104px;
		}
		.headline[data-size='76'] {
			font-size: 76px;
		}
		.headline[data-size='56'] {
			font-size: 56px;
		}
		.headline span:nth-child(2) {
			padding-inline-start: 33%;
		}
		.headline span:nth-child(3) {
			padding-inline-start: 16.6%;
		}
		.machine {
			padding-inline: 32px;
		}
		.ledge {
			gap: 240px;
			padding: 32px 32px 16px;
		}
		.ledge p {
			font-size: 34px;
			line-height: 40px;
		}
		.cover {
			aspect-ratio: auto;
			block-size: 720px;
		}
		.cover.bare {
			block-size: 320px;
		}
		.cover.notched {
			--tab: 120px;
			mask-size:
				240px var(--tab),
				100% calc(100% - var(--tab) + 1px);
		}
		.summary {
			display: none;
		}
		.pill button.summary {
			display: none;
		}
		.pill {
			inline-size: auto;
			padding: 10px;
		}
		.pill .point {
			display: block;
			padding: 4px 24px;
			border-inline-end: 1px solid var(--color-border);
		}
		.point span {
			display: block;
			color: var(--color-text-muted);
		}
		.point bdi {
			font: 500 26px/32px var(--retreat-display);
			white-space: nowrap;
		}
		.from {
			display: block;
			padding-inline: 12px;
		}
	}
	@media (min-width: 1024px) {
		.hotel {
			display: grid;
			grid-template-columns: 420px 1fr;
			gap: 100px;
			padding: 160px 120px 200px;
		}
		.pair {
			flex-direction: row;
			align-items: flex-start;
			margin: 0;
		}
		.pair img {
			inline-size: 520px;
			max-inline-size: 66%;
		}
		.pair img + img {
			inline-size: 400px;
			max-inline-size: 50%;
			margin: 320px 0 0;
			margin-inline-start: -100px;
		}
		h2 {
			font-size: 64px;
			line-height: 68px;
		}
		.know {
			display: grid;
			grid-template-columns: 320px 1fr;
			gap: 80px;
			padding: 160px 120px 0;
		}
		.rows > div {
			display: grid;
			grid-template-columns: 200px 1fr;
			align-items: baseline;
		}
		.rows p {
			font-size: 32px;
			line-height: 40px;
		}
		.gallery,
		.amenities {
			padding: 128px 120px 0;
		}
		.foot {
			padding: 120px 64px 160px;
		}
		.name {
			font-size: 120px;
			line-height: 128px;
		}
	}
	.find {
		max-inline-size: 72rem;
		margin-inline: auto;
		padding: var(--space-8) var(--space-4);
	}
</style>
