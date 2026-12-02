<script lang="ts">
	import Visit from '#lib/guest/parts/about/Visit.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import GuestFooter from '../../GuestFooter.svelte';
	import Amenities from '../../parts/about/Amenities.svelte';
	import Description from '../../parts/about/Description.svelte';
	import Gallery from '../../parts/about/Gallery.svelte';
	import Reviews from '../../parts/about/Reviews.svelte';
	import Notices from '../../parts/Notices.svelte';
	import Times from '../../parts/about/Times.svelte';
	import Stepper from '../../parts/Stepper.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import { cancellationTerms } from '../../cancellation.ts';
	import { photoSet, photoSrc } from '../../photos.ts';
	import Header from './Header.svelte';
	import Nights from './Nights.svelte';
	import Room from './Room.svelte';
	import StaySheet from './StaySheet.svelte';

	let { b }: { b: Booking } = $props();
	let open = $state(false);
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
	const rules = $derived([...new Set(info.ratePlans.filter((p) => !p.monthly).map((p) => b.t(cancellationTerms(p).key, cancellationTerms(p).params)))]);
	const steps = $derived([
		['guest.step.book', info.payments.map((k) => b.t(`guest.pay.${k}`)).join(', ')],
		['guest.step.checkinOnline', ''],
		['guest.arrive', info.checkIn ? b.t('guest.checkin.time', { time: info.checkIn }) : '']
	]);

	const toRooms = () => document.getElementById('rooms')?.scrollIntoView?.();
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

<section class="hero" class:bare={!cover} aria-label={info.name}>
	{#if cover}
		<img src={photoSrc(b.slug, cover.id, 800)} srcset={photoSet(b.slug, cover.id)} sizes="100vw" alt={cover.caption} fetchpriority="high" />
	{/if}
	<Header {b} home />
	<h1>
		{#if tagline}<span class="visually-hidden">{info.name}: </span><bdi>{tagline}</bdi>{:else}{info.name}{/if}
	</h1>
	{#if b.note('tagline')}<p class="machine">{b.note('tagline')}</p>{/if}
</section>

<main id="main">
	<form class="console" data-part="console" aria-label={b.t('guest.yourNights')} onsubmit={search} {@attach watch}>
		<div class="when"><Nights {b} onopen={() => (open = true)} /></div>
		<div class="who">
			<Stepper {b} label={b.t('guest.adults')} bind:value={b.adults} min={1} max={16} />
			<Stepper {b} label={b.t('guest.children')} bind:value={b.children} min={0} max={8} />
			<Stepper {b} label={b.t('guest.rooms')} bind:value={b.rooms} min={1} max={4} />
		</div>
		<span class="go"><Button type="submit" block disabled={b.busy}>{b.t('guest.search')}</Button></span>
		{#if b.ages.length || !b.seller}
			<div class="extra">
				{#each b.ages as age, i (i)}
					<Field label={b.t('guest.childAge', { n: i + 1 })} inputmode="numeric" bind:value={() => age, (v) => b.setAge(i, v)} />
				{/each}
				{#if !b.seller}
					<details>
						<summary>{b.t('guest.promo')}</summary>
						<Field label={b.t('guest.promo')} bind:value={b.promo} />
					</details>
				{/if}
			</div>
		{/if}
	</form>

	<section id="rooms" class="band">
		<div class="heading">
			<h2>{b.t('guest.rooms')}</h2>
			<p><bdi>{range}</bdi> · {b.t('guest.adults')} {b.adults} · {b.t('guest.rooms')} {b.rooms}</p>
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
									<span class="what">
										<span>{card.type.name}</span>
										{#if card.left}<span class="left">{b.t('guest.left', { count: card.left })}</span>{/if}
									</span>
									<bdi>{card.from === null ? b.t('guest.soldOut') : b.money(card.from)}</bdi>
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
				<div class="words"><Description {b} /></div>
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
	<section class="find"><Visit {b} /></section>
</main>

<div class="end">
	<section class="call" aria-label={b.t('guest.findUs')}>
		{#if phone}
			<p class="quiet">{b.t('guest.callUs')}</p>
			<a class="number" href={tel}><bdi dir="ltr">{phone}</bdi></a>
		{/if}
		<div class="facts">
			<div>
				{#if address}<p><bdi>{address}</bdi></p>{/if}
				{#if info.checkIn}<p>{b.t('guest.checkin.time', { time: info.checkIn })}</p>{/if}
				<p class="quiet">{info.payments.map((k) => b.t(`guest.pay.${k}`)).join(', ')}</p>
			</div>
			<div>
				{#each rules as rule (rule)}<p>{rule}</p>{/each}
				{#if info.legal.vatPercent > 0}<p>{b.t('guest.vatIncluded', { rate: info.legal.vatPercent })}</p>{/if}
				{#each b.policyItems as [field, text] (field)}<p class="own" dir="auto"><strong>{b.t(`guest.policy.${field}`)}</strong> {text}</p>{/each}
				{#if b.policyItems.some(([field]) => b.machine(field))}<p class="quiet">{b.t('guest.machine')}</p>{/if}
			</div>
		</div>
	</section>
	<GuestFooter legal={info.legal} slug={b.slug} credit={b.info.site.photos.length > 0} t={b.t} />
</div>

{#if !consoleSeen}
	<section class="capsule" data-part="book-bar" aria-label={b.t('guest.chooseDates')}>
		<Button onclick={() => (open = true)}>
			<bdi>{range}</bdi>{#if Number.isFinite(from)}, {b.t('guest.roomsFrom', { amount: b.money(from) })}{/if}<span class="visually-hidden">, {b.t('guest.change')}</span>
		</Button>
	</section>
{/if}
<StaySheet {b} bind:open onsearch={search} />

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
	}

	.hero {
		position: relative;
		display: flex;
		flex-direction: column;
		min-block-size: 560px;
		overflow: hidden;
	}
	.hero.bare {
		min-block-size: 320px;
	}
	.hero > img {
		position: absolute;
		inset: 0;
		inline-size: 100%;
		block-size: 100%;
		object-fit: cover;
	}
	.hero > :global([data-part='header']) {
		position: relative;
		z-index: 2;
	}
	.hero h1 {
		position: relative;
		margin: auto 0 0;
		padding: 120px 16px 88px;
		background: linear-gradient(to top, rgb(7 10 18 / 1), rgb(7 10 18 / 0.72) 55%, rgb(7 10 18 / 0));
		color: var(--palette-text-inverse);
		font: 300 32px / 40px var(--tech-sans);
		letter-spacing: -0.03em;
		overflow-wrap: anywhere;
	}
	.machine {
		position: relative;
		padding: 0 16px 72px;
		margin-block-start: -72px;
		font: var(--font-label);
	}

	.console {
		position: relative;
		display: grid;
		gap: 16px;
		margin: -64px 12px 0;
		padding: 16px;
		border: 1px solid var(--palette-border);
		border-radius: 20px;
		background: var(--palette-surface);
		box-shadow: var(--shadow-float);
	}
	.who {
		display: flex;
		flex-wrap: wrap;
		gap: 12px 24px;
	}
	.who :global([data-part='stepper']) {
		display: grid;
		grid-template-columns: repeat(3, auto);
		gap: 4px 6px;
	}
	.who :global([data-part='stepper'] > span) {
		grid-column: 1 / -1;
		color: var(--color-text-muted);
		font: var(--font-label);
	}
	.go :global(.button) {
		min-block-size: 56px;
	}
	.extra {
		grid-column: 1 / -1;
		margin-block-end: -8px;
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 12px;
	}
	summary {
		display: flex;
		align-items: center;
		min-block-size: var(--control-height);
		color: var(--color-action-ink);
		font: var(--font-label);
		cursor: pointer;
	}

	.band {
		padding: 64px 12px;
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
		padding: 24px;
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
		margin-block-start: 24px;
		color: var(--palette-text-subtle);
		font: 300 18px / 30px var(--tech-sans);
	}
	.tiles :global(ul) {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 220px), 1fr));
		gap: 12px;
	}
	.tiles :global(li) {
		display: flex;
		align-items: center;
		min-block-size: 72px;
		padding: 0 24px;
		border: 0;
		border-radius: 20px;
		background: var(--palette-surface);
		font: 300 18px / 24px var(--tech-sans);
	}
	.strip :global(ul) {
		display: grid;
		grid-auto-flow: row;
		grid-template-columns: minmax(0, 1fr);
		gap: 24px;
		margin-block-start: 32px;
	}
	.strip :global(img) {
		block-size: auto;
		aspect-ratio: 4 / 3;
		border-radius: 20px;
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
	.facts {
		display: grid;
		gap: 24px;
		margin-block-start: 32px;
		padding-block-start: 24px;
		border-block-start: 1px solid var(--palette-border);
		font: var(--font-label);
	}
	.own {
		white-space: pre-line;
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
		.strip :global(ul) {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		a.number {
			font-size: 72px;
		}
		.facts {
			grid-template-columns: 1fr 1fr;
			gap: 48px;
		}
	}
	@media (min-width: 1024px) {
		.hero {
			min-block-size: max(900px, 100svh);
		}
		.hero.bare {
			min-block-size: 480px;
		}
		.hero > :global([data-part='header']) {
			margin-block-start: 24px;
		}
		.hero h1 {
			padding: 240px max(24px, (100% - 1200px) / 2) 272px;
			font: 300 60px / 68px var(--tech-sans);
			max-inline-size: none;
			padding-inline-end: max(24px, 100% - 680px - (100% - 1200px) / 2);
		}
		.console {
			grid-template-columns: minmax(0, 1fr) auto auto;
			align-items: center;
			gap: 16px 32px;
			max-inline-size: 1200px;
			margin: -232px auto 0;
			padding: 20px 32px;
			box-sizing: border-box;
			inline-size: calc(100% - 48px);
		}
		.who {
			flex-wrap: nowrap;
			padding-inline-start: 32px;
			border-inline-start: 1px solid var(--palette-border);
		}
		.go :global(.button) {
			min-block-size: 112px;
			padding-inline: 32px;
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
			grid-template-columns: minmax(0, 712fr) minmax(0, 464fr);
			grid-template-rows: auto 1fr;
			gap: 24px;
			align-items: start;
		}
		nav {
			display: block;
			grid-column: 2;
			grid-row: 1;
		}
		nav ul {
			display: flex;
			flex-direction: column;
			gap: 10px;
			margin-block-end: 12px;
		}
		nav button {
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
	.find {
		max-inline-size: 72rem;
		margin-inline: auto;
		padding: var(--space-8) var(--space-4);
	}
</style>
