<script lang="ts">
	import AboutBottom from '#lib/guest/parts/about/AboutBottom.svelte';
	import Button from '#lib/ui/Button.svelte';
	import GuestFooter from '../../GuestFooter.svelte';
	import Amenities from '../../parts/about/Amenities.svelte';
	import Description from '../../parts/about/Description.svelte';
	import Gallery from '../../parts/about/Gallery.svelte';
	import Reviews from '../../parts/about/Reviews.svelte';
	import Notices from '../../parts/Notices.svelte';
	import Times from '../../parts/about/Times.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import { photoSet, photoSrc } from '../../photos.ts';
	import Icon from '#lib/ui/Icon.svelte';
	import Header from './Header.svelte';
	import Room from './Room.svelte';
	import DateSheet from '../../parts/DateSheet.svelte';
	import { scrollToRooms } from '../../scrollToRooms.ts';

	let { b }: { b: Booking } = $props();
	let open = $state(false);
	let allText = $state(false);
	let picked = $state('');
	let consoleSeen = $state(true);

	const info = $derived(b.info);
	const phone = $derived(info.legal.phone);
	const tel = $derived(`tel:${phone.replace(/[^+\d]/g, '')}`);
	const address = $derived(info.address || info.legal.address);
	const tagline = $derived(b.siteText('tagline'));
	const cover = $derived(info.site.photos.find((p) => p.cover));
	// The shared gallery shows every photo, so it gets the booking without the cover.
	const filmstrip = $derived(info.site.photos.filter((p) => !p.cover));
	const rest = $derived(
		Object.create(b, { info: { value: { ...info, site: { ...info.site, photos: filmstrip } } } }) as Booking
	);
	const selected = $derived(b.cards.find((c) => c.type.id === picked)?.type.id ?? b.cards[0]?.type.id);
	const from = $derived(Math.min(...b.cards.flatMap((c) => (c.from === null ? [] : [c.from]))));
	const range = $derived(
		b.nights > 0
			? new Intl.DateTimeFormat(b.locale, { day: 'numeric', month: 'short', timeZone: 'UTC' }).formatRange(new Date(`${b.from}T00:00:00Z`), new Date(`${b.to}T00:00:00Z`))
			: b.t('guest.chooseDates')
	);
	const steps = $derived([
		['guest.step.book', info.payments.map((k) => b.t(`guest.pay.${k}`)).join(b.t('guest.comma'))],
		['guest.step.checkinOnline', ''],
		['guest.arrive', info.checkIn ? b.t('guest.checkin.time', { time: info.checkIn }) : '']
	]);

	const toRooms = () => void scrollToRooms();
	async function search(event?: Event) {
		event?.preventDefault();
		if (b.nights < 1) {
			open = true;
			return;
		}
		if (!b.searched) await b.search();
		toRooms();
	}
	// The console shrinks to a capsule once it has left the screen.
	const watch = (node: HTMLElement) => {
		if (typeof IntersectionObserver === 'undefined') return;
		const observer = new IntersectionObserver(([entry]) => (consoleSeen = entry.isIntersecting));
		observer.observe(node);
		return () => observer.disconnect();
	};
</script>

<Header {b} home />
<section class="hero" class:bare={!cover} aria-label={info.name}>
	{#if cover}
		<img src={photoSrc(b.slug, cover.id, 800)} srcset={photoSet(b.slug, cover.id)} sizes="100vw" alt={cover.caption} fetchpriority="high" />
	{/if}
	<h1 class:visually-hidden={tagline}>
		{info.name}
	</h1>
	{#if tagline}<p class="slogan"><bdi>{tagline}</bdi></p>{/if}
	{#if b.note('tagline')}<p class="machine">{b.note('tagline')}</p>{/if}
</section>

<main id="main">
	<form class="console" data-part="console" aria-label={b.t('guest.yourNights')} onsubmit={search} {@attach watch}>
		<button type="button" class="dates" onclick={() => (open = true)}><bdi>{range}</bdi>{' · '}{b.adults} {b.t('guest.adults').toLowerCase()}<span class="visually-hidden">{b.t('guest.comma')}{b.t('guest.change')}</span></button>
	</form>

	<section id="rooms" class="band">
		<div class="heading">
			<h2>{b.t('guest.rooms')}</h2>
			<p><bdi>{range}</bdi>{' · '}{b.adults} {b.t('guest.adults').toLowerCase()} · {b.t('guest.rooms')} {b.rooms}</p>
		</div>
		{#if b.seller}
			<p><strong>{b.t('guest.sellerPrice', { name: info.sellerName })}</strong> <span class="quiet">{b.t('guest.sellerNote')}</span></p>
		{/if}
		<Times {b} /><Notices {b} />
		{#if b.busy && !b.searched}<p role="status">{b.t('guest.loadingRooms')}</p>{/if}
		{#if b.cards.length}
			<div class="stage-grid">
				<nav data-part="room-list" aria-label={b.t('guest.allRooms')}>
					<ul>
						{#each b.cards as card (card.type.id)}
							{@const photo = card.type.photos?.[0]}
							<li>
								<button type="button" aria-pressed={card.type.id === selected} onclick={() => (picked = card.type.id)}>
									{#if photo}<img src={photoSrc(b.slug, photo.id, 400)} alt="" loading="lazy" />{/if}
									{#if card.type.id === selected}<Icon name="check" />{/if}<span class="what">
										<span>{card.type.name}</span>
										{#if card.left}<span class="left">{b.t('guest.left', { count: card.left })}</span>{/if}
									</span>
									<bdi class:sold={card.from === null}>{#if card.from === null}<Icon name="alert" />{/if}{card.from === null ? b.t('guest.soldOut') : b.money(card.from)}</bdi>
								</button>
							</li>
						{/each}
					</ul>
					<p class="quiet">{b.t('guest.totalsFor', { nights: b.t('guest.nights', { count: b.nights }) })}</p>
				</nav>
				<ul class="rooms" data-part="rooms">
					{#each b.cards as card (card.type.id)}<Room {b} {card} shown={card.type.id === selected} />{/each}
				</ul>
			</div>
		{/if}
	</section>

	<section id="arrive" class="band tinted">
		<h2>{b.t('guest.arrive')}</h2>
		<ol>
			{#each steps as [key, text], i (key)}
				<li>
					<span class="number" aria-hidden="true">{i + 1}</span>
					<div>
						<h3>{b.t(key)}</h3>
						{#if text}<p class="quiet">{text}</p>{/if}
					</div>
				</li>
			{/each}
		</ol>
	</section>

	{#if b.siteText('description') || info.site.amenities.length}
		<section class="band hotel">
			<div>
				<h2>{b.t('guest.theHotel')}</h2>
				<div class="words" class:all={allText}><Description {b} /></div>
				{#if b.siteText('description') && !allText}<button type="button" class="read" onclick={() => (allText = true)}>{b.t('guest.seeMore')}</button>{/if}
			</div>
			<div class="tiles"><Amenities {b} /></div>
		</section>
	{/if}

	{#if filmstrip.length}
		<section class="band tinted strip">
			<h2>{b.t('guest.photos')}</h2>
			<Gallery b={rest} />
		</section>
	{/if}

	{#if info.reviews.count > 0}<section class="band reviews"><Reviews {b} /></section>{/if}
	<AboutBottom {b} />
</main>

<div class="end">
	{#if phone}
		<section class="call" aria-label={b.t('guest.callUs')}>
			<p class="quiet">{b.t('guest.callUs')}</p>
			<a class="number" href={tel}><bdi dir="ltr">{phone}</bdi></a>
		</section>
	{/if}
	<GuestFooter legal={info.legal} slug={b.slug} name={info.name} credit={b.info.site.photos.length > 0} t={b.t} />
</div>

{#if !consoleSeen}
	<section class="capsule" data-part="book-bar" aria-label={b.t('guest.chooseDates')}>
		<Button onclick={() => (open = true)}>
			<bdi>{range}</bdi>{#if Number.isFinite(from)}{b.t('guest.comma')}{b.t('guest.roomsFrom', { amount: b.money(from) })}{/if}<span class="visually-hidden">{b.t('guest.comma')}{b.t('guest.change')}</span>
		</Button>
	</section>
{/if}
<DateSheet {b} bind:open onsearch={search} />

<style>
	h2,
	h3,
	p {
		margin: 0;
	}
	ul,
	ol {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.visually-hidden {
		position: absolute;
		inline-size: var(--size-hidden);
		block-size: var(--size-hidden);
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
	.quiet {
		color: var(--color-text-muted);
		font: var(--font-label);
		margin-block: 8px 12px;
	}

	.hero {
		position: relative;
		display: flex;
		flex-direction: column;
		aspect-ratio: 16 / 10;
		overflow: hidden;
	}
	.hero > img {
		position: absolute;
		inset: 0;
		inline-size: 100%;
		block-size: 100%;
		object-fit: cover;
	}
	.hero h1,
	.hero .slogan {
		position: relative;
		margin: auto 0 0;
		padding: 72px 16px 16px;
		background: linear-gradient(to top, rgb(7 10 18 / 1), rgb(7 10 18 / 0.72) 55%, rgb(7 10 18 / 0));
		color: var(--palette-text-inverse);
		font: 300 32px / 40px var(--tech-sans);
		letter-spacing: -0.03em;
		overflow-wrap: anywhere;
	}
	.hero h1.visually-hidden {
		position: absolute;
		padding: 0;
	}
	.machine {
		position: relative;
		padding: 8px 16px 0;
		font: var(--font-label);
	}

	/* One capsule (56) with 16 around it; the sheet holds the guests and the promo code. */
	.console {
		margin: 16px 12px 0;
	}
	.dates {
		display: flex;
		align-items: center;
		justify-content: center;
		inline-size: 100%;
		min-block-size: 56px;
		padding-inline: 24px;
		border: 1px solid var(--palette-border);
		border-radius: 28px;
		background: var(--palette-surface);
		box-shadow: var(--shadow-float);
		color: var(--color-text);
		font: 500 16px / 24px var(--tech-sans);
		cursor: pointer;
	}

	.band {
		padding: 32px 12px;
		scroll-margin-block-start: 16px;
	}
	.band h2,
	.reviews :global(h3) {
		font: 300 32px / 40px var(--tech-sans);
		letter-spacing: -0.025em;
	}
	.tinted {
		background: var(--tech-band);
	}
	.heading {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		justify-content: space-between;
		gap: 8px;
		margin-block-end: 24px;
	}
	nav {
		margin-block-start: 16px;
		overflow-x: auto;
		scrollbar-width: none;
	}
	nav ul {
		display: flex;
		gap: 8px;
	}
	nav li {
		flex: none;
	}
	nav button {
		display: inline-flex;
		flex: none;
		align-items: center;
		gap: 6px;
		min-block-size: 44px;
		justify-content: center;
		padding-block: 6px;
		max-inline-size: 180px;
		padding: 0 16px;
		border: 2px solid var(--palette-border-strong);
		border-radius: 22px;
		background: var(--palette-surface);
		color: var(--color-text);
		font: 500 14px / 20px var(--tech-sans);
		text-align: start;
		cursor: pointer;
	}
	nav button[aria-pressed='true'] {
		border-color: var(--color-action);
		background: var(--palette-surface-muted);
	}
	nav img,
	nav .left,
	nav bdi:not(.sold) {
		display: none;
	}
	.rooms {
		display: flex;
		flex-direction: column;
		gap: 32px;
	}

	ol {
		display: grid;
		gap: 12px;
		margin-block-start: 24px;
	}
	ol li {
		display: flex;
		gap: 20px;
		padding: 8px 16px;
		min-block-size: 64px;
		box-sizing: border-box;
		border-radius: 20px;
		background: var(--palette-surface);
	}
	.number {
		flex: none;
		font: 800 24px / 48px var(--tech-digits);
	}
	ol .number {
		inline-size: 48px;
		block-size: 48px;
		border: 1px solid var(--palette-border-strong);
		border-radius: 50%;
		text-align: center;
	}
	ol h3 {
		font: 500 20px / 28px var(--tech-sans);
	}
	.hotel {
		display: grid;
		gap: 40px;
	}
	.words :global(.lead),
	.words :global(.lead + .muted),
	.words :global(h2),
	.tiles :global(h3) {
		position: absolute;
		inline-size: var(--size-hidden);
		block-size: var(--size-hidden);
		overflow: hidden;
		clip-path: inset(50%);
	}
	.words :global(.text) {
		display: -webkit-box;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 4;
		line-clamp: 4;
		overflow: hidden;
		margin-block-start: 24px;
		color: var(--palette-text-subtle);
		font: 300 18px / 30px var(--tech-sans);
	}
	.words.all :global(.text) {
		display: block;
		-webkit-line-clamp: unset;
		line-clamp: unset;
	}
	.read {
		min-block-size: 44px;
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--color-action-ink);
		font: 500 16px / 24px var(--tech-sans);
		text-decoration: underline;
		cursor: pointer;
	}
	.tiles :global(ul) {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.tiles :global(li) {
		display: flex;
		align-items: center;
		min-block-size: 44px;
		padding: 0 16px;
		border: 0;
		border-radius: 22px;
		background: var(--palette-surface);
		font: 300 18px / 24px var(--tech-sans);
	}
	/* A filmstrip: 120 px thumbs that scroll sideways, each one opens the viewer. */
	.strip :global(ul) {
		display: flex;
		gap: 12px;
		margin-block-start: 24px;
		overflow-x: auto;
		scroll-snap-type: x proximity;
	}
	/* Few photos share the row; many scroll. */
	.strip :global(li) {
		flex: 1 0 240px;
		max-inline-size: 600px;
		scroll-snap-align: start;
	}
	.strip :global(img) {
		display: block;
		inline-size: 100%;
		block-size: auto;
		aspect-ratio: 4 / 3;
		border-radius: 12px;
		object-fit: cover;
	}
	.reviews :global(h3 + p) {
		margin-block: 16px 24px;
		color: var(--color-text-muted);
	}
	.reviews :global(h3 + p strong) {
		margin-inline-end: 8px;
		color: var(--color-text);
		font: 800 56px / 1 var(--tech-digits);
	}
	.reviews :global(li > :is(strong, span)) {
		order: 1;
	}
	.reviews :global(ul) {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 320px), 1fr));
		gap: 24px;
	}
	.reviews :global(ul li:nth-child(n + 2)) {
		display: none;
	}
	.reviews :global(li) {
		display: flex;
		flex-direction: column;
		gap: 12px;
		padding: 32px;
		border-radius: 20px;
		background: var(--palette-surface);
	}
	.reviews :global(li > .text:not(.muted)) {
		order: -1;
		font: 300 22px / 34px var(--tech-sans);
	}
	.reviews :global(li > .text.muted) {
		padding: 12px 16px;
		border-radius: 12px;
		background: var(--palette-surface-muted);
	}

	.end {
		background: var(--tech-band);
		padding-block-end: 88px;
	}
	.call {
		max-inline-size: 1200px;
		margin-inline: auto;
		padding: 56px 16px 32px;
		overflow-wrap: anywhere;
	}
	a.number {
		display: inline-block;
		min-block-size: var(--control-height);
		color: var(--color-text);
		font: 800 40px / 1.3 var(--tech-digits);
		text-decoration: none;
	}



	.capsule {
		position: fixed;
		z-index: 4;
		inset-inline: 12px;
		inset-block-end: 12px;
		display: flex;
		justify-content: center;
	}
	.capsule :global(.button) {
		min-block-size: 56px;
		padding-inline: 24px;
		white-space: normal;
		border-radius: 20px;
		box-shadow: var(--shadow-float);
	}

	@media (min-width: 640px) {
		a.number {
			font-size: 72px;
		}

	}
	@media (min-width: 1024px) {
		.hero {
			aspect-ratio: auto;
			block-size: 480px;
		}
		.hero h1,
		.hero .slogan {
			padding: 160px max(24px, calc((100% - 1200px) / 2)) 32px;
			font: 300 60px / 68px var(--tech-sans);
			max-inline-size: none;
			padding-inline-end: max(24px, 100% - 680px - (100% - 1200px) / 2);
		}
		.console {
			max-inline-size: 640px;
			margin: 24px auto 0;
		}
		.band {
			padding: 104px max(24px, (100% - 1200px) / 2);
		}
		.band h2,
		.reviews :global(h3) {
			font-size: 44px;
			line-height: 52px;
		}
		.stage-grid {
			display: grid;
			grid-template-columns: minmax(0, 280px) minmax(0, 680px);
			grid-template-rows: auto 1fr;
			gap: 24px;
			align-items: start;
			justify-content: center;
		}
		nav {
			display: block;
			grid-column: 1;
			grid-row: 1 / span 2;
		}
		nav ul {
			display: flex;
			flex-direction: column;
			gap: 10px;
			margin-block-end: 12px;
		}
		nav button {
			max-block-size: none;
			max-inline-size: none;
			display: flex;
			align-items: center;
			gap: 16px;
			inline-size: 100%;
			min-block-size: 76px;
			padding: 8px 16px 8px 8px;
			border: 2px solid var(--palette-border);
			border-radius: 16px;
			background: var(--palette-surface);
			color: var(--color-text);
			text-align: start;
			cursor: pointer;
		}
		nav button[aria-pressed='true'] {
			border-color: var(--color-action);
			background: var(--palette-surface-muted);
		}
		nav img,
		nav bdi {
			display: block;
		}
		nav .left {
			display: inline-block;
		}
		nav img {
			inline-size: 72px;
			block-size: 72px;
			object-fit: cover;
			border-radius: 8px;
		}
		nav .what {
			flex: 1;
			display: flex;
			flex-direction: column;
			align-items: flex-start;
			font: 500 20px / 28px var(--tech-sans);
		}
		nav .left {
			padding: 0 10px;
			border: 1px solid var(--color-action);
			border-radius: 8px;
			color: var(--color-action-ink);
			font: 500 14px / 20px var(--tech-sans);
		}
		nav bdi {
			font: 800 32px / 40px var(--tech-digits);
		}
		.rooms {
			display: contents;
		}
		ol {
			grid-template-columns: repeat(3, 1fr);
			gap: 24px;
			margin-block-start: 40px;
		}
		.hotel {
			grid-template-columns: 480px 1fr;
			gap: 96px;
		}
		.call {
			padding: 88px 24px 40px;
		}
		.end {
			padding-block-end: 0;
		}
	}

	@media (max-height: 500px) {
		.capsule {
			position: static;
		}
	}
	/* On a phone the chips follow the capsule at once, so the rooms heading is read aloud but not drawn. */
	@media (max-width: 1023px) {
		#rooms {
			padding-block-start: 16px;
		}
		#rooms .heading {
			position: absolute;
			inline-size: var(--size-hidden);
			block-size: var(--size-hidden);
			overflow: hidden;
			clip-path: inset(50%);
		}
	}
	@media (min-width: 1280px) {
		.stage-grid {
			grid-template-columns: minmax(0, 300px) minmax(0, 860px);
			gap: 40px;
		}
	}
</style>
