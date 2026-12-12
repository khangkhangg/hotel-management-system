<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import type { Booking } from '#lib/guest/booking.svelte.ts';
	import type { RoomCard } from '#lib/guest/cards.ts';
	import RateList from '#lib/guest/parts/RateList.svelte';
	import RoomFacts from '#lib/guest/parts/RoomFacts.svelte';
	import RoomPhotos from '#lib/guest/parts/RoomPhotos.svelte';
	import { photoSet, photoSrc } from '#lib/guest/photos.ts';

	let { b, card, flip }: { b: Booking; card: RoomCard; flip: boolean } = $props();
	let open = $state(false);
	let seen = $state(0);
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

<li class="band" class:bare={!photos.length} class:flip data-part="room" data-side={flip ? 'end' : 'start'}>
	{#if photos.length}
		<div class="photo">
			<div class="swipe" onscrollcapture={(e) => {
							const el = e.target as HTMLElement;
							seen = Math.round(el.scrollLeft / (el.clientWidth || 1));
						}}><RoomPhotos {b} {photos} /></div>{#if photos.length > 1}<span class="counter" data-part="photo-counter">{seen + 1} / {photos.length}</span>{/if}
		</div>
	{/if}
	<div class="field">
		<div class="title"><h3>{room.name}</h3>{#if price}<p class="price" class:long={price.length > 9}><bdi>{price}</bdi></p>{/if}</div>
					<p class="caption">{#if price}{b.t('guest.nights', { count: b.nights })}, {b.t('guest.withTaxes')}{:else}{b.t('guest.soldOut')}{/if}{#if card.left} · <strong>{b.t('guest.left', { count: card.left })}</strong>{/if}</p>
					{@render words()}
					<RoomFacts {b} type={room} />
					<RateList {b} {card} collapsed />
		<div class="more"><Button variant="quiet" onclick={() => (open = true)}>{b.t('guest.roomDetails')}</Button></div>
	</div>
	{#if open}
		<Dialog title={b.t('guest.roomDetails')} closeLabel={b.t('guest.roomDetails.close')} full bind:open>
			<div class="detail">
				<div class="side">
					{@render pictures(photos.slice(0, 1))}
					<dl>
						{#if size}<div><dt>{b.t('guest.sizeLabel')}</dt><dd>{size}</dd></div>{/if}
						{#if room.beds}<div><dt>{b.t('guest.bed')}</dt><dd>{b.bedText(room.beds)}</dd></div>{/if}
						<div><dt>{b.t('guest.guests')}</dt><dd>{upTo}</dd></div>
						{#if room.amenities.length}<div><dt>{b.t('guest.inRoom')}</dt><dd>{room.amenities.map(b.amenity).join(', ')}</dd></div>{/if}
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
	.photo {
		position: relative;
		aspect-ratio: 4 / 3;
		background: var(--modern-navy);
		color: var(--modern-on-navy);
	}
	.swipe {
		position: absolute;
		inset: 0;
		--room-photo-ratio: 4 / 3;
	}
	.counter {
		position: absolute;
		inset-block-end: 8px;
		inset-inline-end: 8px;
		min-inline-size: 44px;
		padding: 0 8px;
		font: 600 14px / 28px var(--font-family);
		text-align: center;
		background: var(--modern-navy);
		color: var(--modern-on-navy);
		pointer-events: none;
	}
	.field,
	.rates {
		display: flex;
		flex-direction: column;
		justify-content: center;
		gap: 8px;
		min-inline-size: 0;
		padding: 16px 0 0;
	}
	.field :global([data-part='room-facts']) {
		/* One row of whole chips: a chip that does not fit wraps out of sight, never half cut; Room details lists them all. */
		block-size: 32px;
		overflow: hidden;
	}
	.title {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: 16px;
	}
	.title h3 {
		margin: 0;
		font: 600 24px / 30px var(--modern-serif);
		overflow-wrap: normal;
		hyphens: manual;
	}
	.title strong {
		white-space: nowrap;
		color: var(--color-status-warning-fg);
	}
	.small,
	.caption {
		margin: 0;
		font-size: 14px;
		line-height: 20px;
		color: var(--color-text-muted);
	}
	.text {
		font-size: 15px;
		line-height: 22px;
		display: -webkit-box;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		overflow: hidden;
		margin: 0;
	}
	.price {
		margin: 0;
		font: 600 24px / 30px var(--modern-serif);
		letter-spacing: -0.02em;
		white-space: nowrap; /* never leave the currency sign alone on a line */
	}
	.price.long {
		font-size: 20px;
	}
	.more :global(.button.quiet) {
		min-block-size: 44px;
		padding-inline: 0;
		text-decoration: underline;
	}
	.name {
		font: 600 30px / 36px var(--modern-serif);
		overflow-wrap: anywhere;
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
	.rates h3 {
		font: 600 32px / 38px var(--modern-serif);
	}
	@media (min-width: 1024px) {
		.band {
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
			gap: 40px;
			align-items: center;
		}
		.detail {
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		}
		.band.bare {
			grid-template-columns: minmax(0, 1fr);
		}
		.flip .photo {
			order: 1;
		}
		.title {
			flex-direction: column;
			align-items: flex-start;
			gap: 8px;
		}
		.title h3 {
			font-size: 40px;
			line-height: 46px;
		}
		.price {
			font-size: 64px;
			line-height: 68px;
		}
		.price.long {
			font-size: 48px;
			line-height: 56px;
		}
		.text {
			-webkit-line-clamp: unset;
		}
	}
	@media (min-width: 1024px) and (max-width: 1279px) {
		.band:not(.bare) {
			grid-template-columns: minmax(0, 480fr) minmax(0, 440fr);
		}
		.band.flip:not(.bare) {
			grid-template-columns: minmax(0, 440fr) minmax(0, 480fr);
		}
	}
	@media (min-width: 1280px) {
		.band {
			gap: 80px;
		}
	}
</style>
