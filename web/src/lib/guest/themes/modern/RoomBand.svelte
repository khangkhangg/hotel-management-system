<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import type { Booking } from '#lib/guest/booking.svelte.ts';
	import type { RoomCard } from '#lib/guest/cards.ts';
	import RateList from '#lib/guest/parts/RateList.svelte';
	import { photoSet, photoSrc } from '#lib/guest/photos.ts';

	let { b, card, flip }: { b: Booking; card: RoomCard; flip: boolean } = $props();
	let open = $state(false);
	const room = $derived(card.type);
	const photos = $derived(room.photos ?? []);
	const language = $derived([b.locale, b.info.defaultLocale, 'en', ...Object.keys(room.descriptions ?? {})].find((l) => room.descriptions?.[l]));
	const size = $derived(room.sizeM2 > 0 ? b.t('guest.size', { count: room.sizeM2 }) : '');
	const upTo = $derived(b.t('guest.upTo', { count: room.maxGuests }));
	const price = $derived(card.from === null ? '' : b.money(card.from));
</script>

{#snippet words()}
	{#if language}
		<p class="text" dir="auto">{room.descriptions![language]}</p>
		{#if room.autoDescriptions?.includes(language)}<p class="small">{b.t('guest.machine')}</p>{/if}
	{/if}
{/snippet}

{#snippet total()}
	{#if price}
		<p class="price" class:long={price.length > 9}><bdi>{price}</bdi></p>
		<p class="caption">{b.t('guest.nights', { count: b.nights })}, {b.t('guest.withTaxes')}</p>
	{:else}
		<p class="caption">{b.t('guest.soldOut')}</p>
	{/if}
{/snippet}

{#snippet pictures(list: typeof photos)}
	{#each list as photo (photo.id)}
		<img src={photoSrc(b.slug, photo.id, 800)} srcset={photoSet(b.slug, photo.id)} sizes="(min-width: 1024px) 50vw, 100vw" alt={photo.caption} loading="lazy" />
	{/each}
{/snippet}

<li class="band" class:flip data-part="room" data-side={flip ? 'end' : 'start'}>
	<div class="photo">
		{#if photos.length}
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<div class="swipe" role="group" aria-label={`${b.t('guest.photos')}: ${room.name}`} tabindex={photos.length > 1 ? 0 : undefined}>{@render pictures(photos)}</div>
		{:else}
			<p class="noPhoto" aria-hidden="true">{room.name}</p>
		{/if}
	</div>
	<div class="field">
		<div class="title">
			<h3>{room.name}</h3>
			{#if card.left}<strong>{b.t('guest.left', { count: card.left })}</strong>{/if}
		</div>
		{@render words()}
		<p class="facts">{[size, room.beds, upTo, ...room.amenities].filter(Boolean).join(', ')}</p>
		{@render total()}
		<RateList {b} {card} />
		<div class="more"><Button variant="quiet" onclick={() => (open = true)}>{b.t('guest.roomDetails')}</Button></div>
	</div>
	{#if open}
		<Dialog title={b.t('guest.roomDetails')} closeLabel={b.t('guest.roomDetails.close')} full bind:open>
			<div class="detail">
				<div class="side">
					{@render pictures(photos.slice(0, 1))}
					<dl>
						{#if size}<div><dt>{b.t('guest.sizeLabel')}</dt><dd>{size}</dd></div>{/if}
						{#if room.beds}<div><dt>{b.t('guest.bed')}</dt><dd>{room.beds}</dd></div>{/if}
						<div><dt>{b.t('guest.guests')}</dt><dd>{upTo}</dd></div>
						{#if room.amenities.length}<div><dt>{b.t('guest.inRoom')}</dt><dd>{room.amenities.join(', ')}</dd></div>{/if}
					</dl>
					{@render pictures(photos.slice(1))}
				</div>
				<div class="rates">
					<div class="title">
						<p class="name">{room.name}</p>
						{#if card.left}<strong>{b.t('guest.left', { count: card.left })}</strong>{/if}
					</div>
					{@render words()}
					{@render total()}
					<h3>{b.t('guest.rates')}</h3>
					<RateList {b} {card} />
				</div>
			</div>
		</Dialog>
	{/if}
</li>

<style>
	.band {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		background: var(--palette-surface);
	}
	.flip {
		background: var(--modern-apricot);
	}
	.flip .facts {
		color: var(--color-text);
	}
	.photo {
		position: relative;
		aspect-ratio: 4 / 5;
		background: var(--modern-navy);
		color: var(--modern-on-navy);
	}
	.swipe {
		position: absolute;
		inset: 0;
		display: flex;
		overflow-x: auto;
		scroll-snap-type: x mandatory;
	}
	.swipe img {
		flex: none;
		inline-size: 100%;
		block-size: 100%;
		object-fit: cover;
		scroll-snap-align: start;
	}
	.noPhoto {
		position: absolute;
		inset: 0;
		display: flex;
		align-items: center;
		padding: var(--modern-pad);
		font: 600 56px / 60px var(--modern-serif);
		overflow-wrap: anywhere;
	}
	.field,
	.rates {
		display: flex;
		flex-direction: column;
		justify-content: center;
		gap: 12px;
		min-inline-size: 0;
		padding: 32px var(--modern-pad);
	}
	.title {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: 16px;
	}
	.title h3 {
		font: 600 30px / 36px var(--modern-serif);
	}
	.title strong {
		white-space: nowrap;
	}
	.facts,
	.small {
		font-size: 14px;
		line-height: 20px;
		color: var(--color-text-muted);
	}
	.price {
		margin-block-start: 16px;
		font: 600 72px / 76px var(--modern-serif);
		letter-spacing: -0.02em;
		overflow-wrap: anywhere;
	}
	.price.long {
		font-size: 48px;
		line-height: 56px;
	}
	.caption {
		font-size: 14px;
		line-height: 20px;
	}
	.more :global(.button.quiet) {
		padding-inline: 0;
		text-decoration: underline;
	}
	.name {
		font: 600 56px / 60px var(--modern-serif);
		overflow-wrap: anywhere;
	}
	.side {
		background: var(--modern-apricot);
	}
	.side img {
		display: block;
		inline-size: 100%;
		aspect-ratio: 1;
		object-fit: cover;
	}
	dl {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 16px 32px;
		margin: 0;
		padding: 32px var(--modern-pad);
	}
	dl div {
		padding-block-start: 12px;
		border-block-start: 1px solid var(--modern-navy);
	}
	dt {
		font-size: 14px;
		color: var(--color-text-muted);
	}
	dd {
		margin: 0;
		font-weight: 600;
	}
	.rates {
		justify-content: flex-start;
	}
	.rates h3 {
		font: 600 32px / 38px var(--modern-serif);
	}
	@media (min-width: 1024px) {
		.band,
		.detail {
			display: grid;
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		}
		.photo {
			aspect-ratio: auto;
			min-block-size: 720px;
		}
		.flip .photo {
			order: 1;
		}
		.swipe img + img {
			display: none;
		}
		.noPhoto {
			font-size: 80px;
			line-height: 84px;
		}
		.title h3 {
			font-size: 40px;
			line-height: 46px;
		}
		.price {
			font-size: 120px;
			line-height: 120px;
		}
		.price.long {
			font-size: 72px;
			line-height: 80px;
		}
	}
</style>
