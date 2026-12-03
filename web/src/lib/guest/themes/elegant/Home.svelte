<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import { cancellationTerms } from '../../cancellation.ts';
	import GuestFooter from '../../GuestFooter.svelte';
	import { onScreen } from '../../onScreen.ts';
	import { roomsSeen } from '../../roomsSeen.ts';
	import { Amenities, Gallery, Policies, Reviews, Times, Visit } from '../../parts/AboutParts.svelte';
	import GuestHeader from '../../parts/GuestHeader.svelte';
	import Notices from '../../parts/Notices.svelte';
	import { photoSet, photoSrc } from '../../photos.ts';
	import Mark from './Mark.svelte';
	import Room from './Room.svelte';
	import StaySheet from './StaySheet.svelte';

	let { b }: { b: Booking } = $props();
	const site = $derived(b.info.site);
	const cover = $derived(site.photos.find((p) => p.cover) ?? site.photos[0]);
	const description = $derived(b.siteText('description'));
	const hotel = $derived(!!description || site.photos.length > 0);
	const from = $derived(Math.min(...b.cards.flatMap((c) => c.from ?? [])));
	const format = (iso: string, options: Intl.DateTimeFormatOptions) =>
		new Intl.DateTimeFormat(b.locale, { ...options, timeZone: 'UTC' }).format(new Date(`${iso}T00:00:00Z`));
	const day = (iso: string) => (iso ? format(iso, { weekday: 'short', day: 'numeric', month: 'short' }) : '');
	const short = (iso: string) => (iso ? format(iso, { day: 'numeric', month: 'short' }) : '');
	const stay = $derived([
		['guest.arriving', day(b.from)],
		['guest.leaving', day(b.to)],
		['guest.guests', `${b.t('guest.adults')} ${b.adults}${b.nChildren ? `, ${b.t('guest.children')} ${b.children}` : ''}, ${b.t('guest.rooms')} ${b.rooms}`]
	]);
	const plan = $derived(b.info.ratePlans[0]);
	const rule = $derived(plan && cancellationTerms(plan));
	const facts = $derived(
		[
			['guest.checkinLabel', b.info.checkIn ? b.t('guest.checkin.time', { time: b.info.checkIn }) : ''],
			['guest.cancelling', rule ? b.t(rule.key, rule.params) : ''],
			['guest.paying', b.info.payments.map((k) => b.t(`guest.pay.${k}`)).join(', ')],
			['guest.taxes', b.info.legal.vatPercent ? b.t('guest.vatIncluded', { rate: b.info.legal.vatPercent }) : '']
		].filter(([, value]) => value)
	);
	let sheet = $state(false);
	let roomsOn = $state(false);
	let formOn = $state(false); // the stay form is on screen, so the bar below must not cover its button
	$effect(() => {
		void b.cards.length; // the list appears once rooms arrive
		return roomsSeen((v) => (roomsOn = v));
	});
</script>

{#snippet links()}
	<nav>
		<a href="#rooms">{b.t('guest.rooms')}</a>
		{#if hotel}<a href="#hotel">{b.t('guest.theHotel')}</a>{/if}
	</nav>
{/snippet}

<section class="hero" class:bare={!cover} data-part="hero" aria-label={b.info.name}>
	{#if cover}
		<img class="cover" src={photoSrc(b.slug, cover.id, 1600)} srcset={photoSet(b.slug, cover.id)} sizes="100vw" alt={cover.caption} fetchpriority="high" />
	{/if}
	<div class="top">
		<GuestHeader {b} {links}>
			{#snippet brand()}
				<details class="menu">
					<summary><Icon name="list" />&nbsp;{b.t('guest.menu')}</summary>
					<div>
						{@render links()}
						<a href={`/book/${b.slug}/manage`}>{b.t('guest.manage')}</a>
					</div>
				</details>
				<span class="centre"><Mark {b} /></span>
			{/snippet}
		</GuestHeader>
	</div>
	<div class="title">
		<h1 class:long={b.info.name.length > 18}>{b.info.name}</h1>
		{#if b.siteText('tagline')}<p dir="auto">{b.siteText('tagline')}</p>{/if}
		{#if b.note('tagline')}<p class="machine">{b.note('tagline')}</p>{/if}
	</div>
</section>

<main id="main">
	<section class="stay" data-part="stay" aria-label={b.t('guest.yourStay')}>
		{#if b.seller}<p class="seller"><strong>{b.t('guest.sellerPrice', { name: b.info.sellerName })}</strong> {b.t('guest.sellerNote')}</p>{/if}
		<div class="lines">
			{#each stay as [label, value] (label)}
				<button type="button" onclick={() => (sheet = true)}><span>{b.t(label)}</span> <bdi>{value}</bdi></button>
			{/each}
			<div class="go" use:onScreen={(v) => (formOn = v)}><button type="button" class="primary" disabled={b.busy || b.nights < 1} onclick={() => b.search()}>{b.t('guest.search')}</button></div>
		</div>
	</section>
	<Times {b} />

	<div class="notices">
		<Notices {b} />
		{#if b.busy && !b.searched}<p aria-busy="true">{b.t('guest.loadingRooms')}</p>{/if}
	</div>

	<ul id="rooms" class="rooms" data-part="rooms">
		{#each b.cards as card, i (card.type.id)}
			<Room {b} {card} second={i === 1} />
		{/each}
	</ul>

	{#if hotel}
		<section id="hotel" class="hotel">
			<h2>{b.t('guest.theHotel')}</h2>
			{#each description.split(/\n+/).filter(Boolean) as paragraph, i (i)}<p dir="auto">{paragraph}</p>{/each}
			{#if b.note('description')}<p class="muted">{b.note('description')}</p>{/if}
		</section>
		{#if site.photos.length}<div class="gallery"><Gallery {b} /></div>{/if}
	{/if}
	{#if b.info.reviews.count}<section class="reviews"><Reviews {b} /></section>{/if}
	{#if site.amenities.length}<section class="amenities"><Amenities {b} /></section>{/if}
	<section class="facts">
		{#each facts as [label, value] (label)}
			<div><h3>{b.t(label)}</h3><p>{value}</p></div>
		{/each}
	</section>
	{#if b.policyItems.length}<section class="policies"><Policies {b} /></section>{/if}
	<section class="find"><Visit {b} /></section>
</main>

<section class="foot" data-part="foot" aria-label={b.t('guest.findUs')}>
	<Mark {b} />
	<p class="name">{b.info.name}</p>
	<GuestFooter legal={b.info.legal} slug={b.slug} credit={b.info.site.photos.length > 0} t={b.t} />
	<a href={`/book/${b.slug}/manage`}>{b.t('guest.manage')}</a>
</section>

<section class="reserve" class:away={roomsOn || formOn} data-part="reserve" aria-label={b.t('guest.step.book')}>
	{#if Number.isFinite(from)}
		<a href="#rooms"><strong>{b.t('guest.reserveFrom', { amount: b.money(from) })}</strong><span><bdi>{short(b.from)}</bdi> – <bdi>{short(b.to)}</bdi></span></a>
	{:else}
		<button type="button" onclick={() => (sheet = true)}><strong>{b.t('guest.chooseDates')}</strong></button>
	{/if}
</section>

{#if sheet}<StaySheet {b} {day} onclose={() => (sheet = false)} />{/if}

<style>
	/* Hero */
	.hero {
		position: relative;
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		min-block-size: 488px;
		overflow: hidden;
		color: #fff;
	}
	.cover {
		position: absolute;
		inset: 0;
		inline-size: 100%;
		block-size: 100%;
		object-fit: cover;
		animation: settle 6s ease-out both;
	}
	@keyframes settle {
		from {
			transform: scale(1.04);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.cover {
			animation: none;
		}
	}
	.hero:not(.bare)::before,
	.hero:not(.bare)::after {
		content: '';
		position: absolute;
		inset-inline: 0;
		z-index: 1;
		pointer-events: none;
	}
	.hero:not(.bare)::before {
		inset-block-start: 0;
		block-size: 180px;
		background: linear-gradient(rgb(0 0 0 / 0.72), rgb(0 0 0 / 0.6) 26%, rgb(0 0 0 / 0.36) 50%, transparent);
	}
	.hero:not(.bare)::after {
		inset-block-end: 0;
		block-size: 210px;
		background: linear-gradient(transparent, rgb(0 0 0 / 0.56) 38%, rgb(0 0 0 / 0.7));
	}
	.bare {
		min-block-size: 360px;
		background: var(--elegant-powder);
		color: var(--color-text);
	}
	.top,
	.title {
		position: relative;
		z-index: 2;
	}
	.title {
		padding-block-end: 20px;
		text-align: center;
	}
	.bare .title {
		margin-block: auto;
	}
	h1 {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 16px;
		font: 400 48px/60px var(--elegant-display);
	}
	h1.long {
		font-size: 36px;
		line-height: 44px;
	}
	h1::before,
	h1::after {
		content: '';
		flex: 1;
		min-inline-size: 12px;
		block-size: 1px;
		background: currentColor;
	}
	.title p {
		margin: 8px 20px 0;
		font: 400 15px/24px var(--elegant-display);
	}
	.title .machine {
		font: var(--font-body);
	}

	/* Header over the hero */
	.top :global([data-part='header']) {
		display: grid;
		grid-template-columns: 1fr auto 1fr;
		min-block-size: 64px;
		padding: 0 8px;
		border: 0;
		background: none;
	}
	.centre {
		grid-area: 1 / 2;
		display: flex;
	}
	.menu {
		grid-area: 1 / 1;
		justify-self: start;
	}
	.menu summary {
		justify-content: center;
		min-inline-size: 48px;
		color: inherit;
		list-style: none;
	}
	.menu div {
		position: absolute;
		z-index: 3;
		display: flex;
		flex-direction: column;
		padding: 8px 20px;
		background: var(--color-surface);
		color: var(--color-text);
	}
	.menu div :global(nav) {
		display: flex;
		flex-direction: column;
	}
	a {
		display: inline-flex;
		align-items: center;
		min-block-size: 44px;
		min-inline-size: 44px;
		color: inherit;
		text-decoration: none;
	}
	.top :global([data-part='header'] > nav) {
		display: none;
		grid-area: 1 / 1;
		gap: 40px;
		font: var(--font-control);
	}
	.top :global(.actions) {
		grid-area: 1 / 3;
		justify-self: end;
	}
	.top :global(.actions .button) {
		display: none;
		color: inherit;
	}
	.top :global(.actions select) {
		border: 0;
		background: transparent;
		color: inherit;
		font: var(--font-control);
	}
	.top :global(option) {
		color: var(--color-text);
		background: var(--color-surface);
	}

	/* Stay lines */
	.stay {
		margin: 16px 20px 0;
	}
	.lines {
		display: flex;
		flex-direction: column;
	}
	.lines > button {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 12px;
		min-block-size: 64px;
		padding: 8px 0;
		border: 0;
		border-block-end: 1px solid var(--color-border);
		background: none;
		color: var(--color-text);
		text-align: end;
		cursor: pointer;
	}
	.lines > button span {
		font: var(--font-control);
		color: var(--color-text-muted);
	}
	.lines > button bdi {
		font: 400 22px/32px var(--elegant-display);
	}
	.go {
		display: flex;
		padding-block-start: 20px;
	}
	.primary {
		inline-size: 100%;
		min-block-size: 56px;
		border: 0;
		background: var(--color-action);
		color: var(--color-action-text);
		font: var(--font-control);
		cursor: pointer;
	}
	.notices {
		max-inline-size: 640px;
		margin-inline: auto;
		padding: 16px 20px 0;
	}

	/* Sections */
	.rooms {
		display: flex;
		flex-direction: column;
		gap: 72px;
		margin: 56px 0 0;
		padding: 0;
		list-style: none;
	}
	.hotel,
	.find,
	.reviews,
	.amenities {
		max-inline-size: 800px;
		margin: 72px auto 0;
		padding-inline: 20px;
		text-align: center;
	}
	.hotel {
		max-inline-size: 560px;
	}
	.hotel h2 {
		margin-block-end: 24px;
	}
	.hotel h2,
	.find :global(h2),
	.reviews :global(h3) {
		font: 400 28px/36px var(--elegant-display);
	}
	.hotel p {
		margin-block-end: 24px;
	}
	.gallery {
		margin-block-start: 48px;
	}
	.amenities {
		padding-block: 48px;
		border-block: 1px solid var(--color-border);
	}
	.facts,
	.policies {
		display: grid;
		gap: 24px;
		margin: 48px 20px 0;
	}
	.facts div {
		border-block-end: 1px solid var(--color-border);
		padding-block-end: 16px;
	}
	.facts h3 {
		font: 400 20px/28px var(--elegant-display);
		margin-block-end: 8px;
	}

	/* Footer */
	.foot {
		display: flex;
		flex-direction: column;
		align-items: center;
		margin-block-start: 72px;
		padding: 72px 20px 96px;
		background: var(--elegant-powder);
		text-align: center;
	}
	.name {
		margin-block-start: 20px;
		font: 400 32px/40px var(--elegant-display);
		overflow-wrap: anywhere;
	}
	.foot > a {
		font: var(--font-control);
	}

	/* The book control stays on screen. */
	.reserve.away {
		display: none;
	}
	.reserve {
		position: fixed;
		inset-inline: 0;
		inset-block-end: 0;
		z-index: 4;
		background: var(--color-action);
		color: var(--color-action-text);
	}
	.reserve > * {
		display: flex;
		justify-content: space-between;
		align-items: center;
		flex-wrap: wrap;
		gap: 8px;
		box-sizing: border-box;
		inline-size: 100%;
		min-block-size: 56px;
		padding: 8px 20px;
		border: 0;
		background: none;
		color: inherit;
		text-align: start;
		cursor: pointer;
	}
	.reserve strong {
		font: 400 20px/28px var(--elegant-display);
	}

	@media (min-width: 744px) {
		h1 {
			gap: 48px;
			font-size: 112px;
			line-height: 124px;
		}
		h1.long {
			font-size: 72px;
			line-height: 84px;
		}
		.hero {
			min-block-size: 760px;
		}
		.bare {
			min-block-size: 480px;
		}
		.title {
			padding-block-end: 48px;
		}
		.title p {
			font-size: 22px;
			line-height: 32px;
		}
		.hero:not(.bare)::before {
			block-size: 230px;
		}
		.hero:not(.bare)::after {
			block-size: 360px;
		}
		.rooms {
			gap: 72px;
			margin-block-start: 96px;
		}
		.hotel,
		.reviews,
		.amenities {
			margin-block-start: 144px;
		}
		.hotel h2,
		.reviews :global(h3) {
			font-size: 40px;
			line-height: 48px;
		}
	}
	@media (min-width: 1024px) {
		.top :global([data-part='header']) {
			min-block-size: 88px;
			padding-inline: 48px 248px;
			grid-template-columns: 1fr auto 1fr;
		}
		.top :global([data-part='header'] > nav) {
			display: flex;
		}
		.menu {
			display: none;
		}
		.top :global(.actions .button) {
			display: inline-flex;
		}
		.top :global(.actions label) {
			order: -1;
		}
		.stay {
			margin: 0 120px;
		}
		.lines {
			display: grid;
			grid-template-columns: 1fr 1fr 1.35fr 232px;
			border-block-end: 1px solid var(--color-border);
			border-inline-start: 1px solid var(--color-border);
		}
		.lines > button {
			flex-direction: column;
			align-items: flex-start;
			justify-content: center;
			gap: 0;
			padding: 20px 32px;
			border-block-end: 0;
			border-inline-end: 1px solid var(--color-border);
			text-align: start;
		}
		.lines > button bdi {
			font-size: 28px;
			line-height: 48px;
		}
		.go {
			align-items: center;
			padding: 20px;
			border-inline-end: 1px solid var(--color-border);
		}
		.gallery {
			margin: 120px 120px 0;
		}
		.facts {
			grid-template-columns: repeat(4, 1fr);
			gap: 48px;
			margin: 64px 120px 0;
		}
		.facts div {
			border: 0;
		}
		.policies {
			margin-inline: 120px;
		}
		.foot {
			padding: 112px 120px 56px;
		}
		.reserve {
			display: none;
			inset: 0 0 auto auto;
			inset-block: 0 auto;
			inset-inline: auto 0;
			inline-size: 232px;
		}
		.reserve > * {
			flex-direction: column;
			align-items: flex-start;
			justify-content: center;
			gap: 0;
			min-block-size: 88px;
			padding-inline: 24px;
		}
	}
</style>
