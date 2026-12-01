<script lang="ts">
	import Dialog from '#lib/ui/Dialog.svelte';
	import RateList from '../../parts/RateList.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import type { RoomCard } from '../../cards.ts';
	import { photoSet, photoSrc } from '../../photos.ts';

	let { b, card, shown }: { b: Booking; card: RoomCard; shown: boolean } = $props();
	let open = $state(false);
	const photos = $derived(card.type.photos ?? []);
	const texts = $derived(card.type.descriptions ?? {});
	const language = $derived([b.locale, b.info.defaultLocale, 'en', ...Object.keys(texts)].find((l) => texts[l]));
	const price = $derived(card.from === null ? '' : b.money(card.from));
	const facts = $derived(
		[
			['guest.sizeLabel', card.type.sizeM2 > 0 ? b.t('guest.size', { count: card.type.sizeM2 }) : ''],
			['guest.bed', card.type.beds],
			['guest.guests', b.t('guest.upTo', { count: card.type.maxGuests })],
			['guest.inRoom', card.type.amenities.join(', ')]
		].filter(([, value]) => value)
	);
</script>

{#snippet about()}
	{#if language}
		<p class="lead">{texts[language]}</p>
		{#if card.type.autoDescriptions?.includes(language)}<p class="quiet">{b.t('guest.machine')}</p>{/if}
	{/if}
	<dl>
		{#each facts as [key, value] (key)}<div><dt>{b.t(key)}</dt><dd>{value}</dd></div>{/each}
	</dl>
{/snippet}

<li data-part="room" data-shown={shown ? '' : undefined}>
	<div class="stage" class:bare={!photos.length}>
		{#if photos[0]}
			<img src={photoSrc(b.slug, photos[0].id, 800)} srcset={photoSet(b.slug, photos[0].id)} sizes="(min-width: 1024px) 712px, 100vw" alt={photos[0].caption} loading="lazy" />
		{/if}
		<div class="caption">
			<div>
				{#if card.left}<strong class="left">{b.t('guest.left', { count: card.left })}</strong>{/if}
				<h3>{card.type.name}</h3>
			</div>
			{#if price}
				<p class="price">
					<bdi class:long={price.length > 9}>{price}</bdi>
					<span>{b.t('guest.nights', { count: b.nights })}, {b.t('guest.withTaxes')}</span>
				</p>
			{/if}
		</div>
	</div>
	<div class="deck">
		{@render about()}
		<RateList {b} {card} />
		{#if photos.length}
			<button type="button" class="more" data-part="room-open" onclick={() => (open = true)}>{b.t('guest.roomDetails')}</button>
		{/if}
	</div>
</li>

{#if open}
	<Dialog title={card.type.name} closeLabel={b.t('guest.close')} wide bind:open>
		<div class="sheet" data-sheet="room">
			{#each photos as photo (photo.id)}
				<img src={photoSrc(b.slug, photo.id, 800)} srcset={photoSet(b.slug, photo.id)} sizes="100vw" alt={photo.caption} loading="lazy" />
			{/each}
			{@render about()}
			<RateList {b} {card} />
		</div>
	</Dialog>
{/if}

<style>
	li {
		display: flex;
		flex-direction: column;
		gap: 12px;
		min-inline-size: 0;
	}
	h3,
	p,
	dl,
	dd {
		margin: 0;
	}
	.stage {
		position: relative;
		display: flex;
		align-items: flex-end;
		aspect-ratio: 3 / 4;
		overflow: hidden;
		border-radius: 20px;
		background: var(--palette-surface);
	}
	.stage.bare {
		aspect-ratio: auto;
		min-block-size: 160px;
	}
	.stage img {
		position: absolute;
		inset: 0;
		inline-size: 100%;
		block-size: 100%;
		object-fit: cover;
	}
	.caption {
		position: relative;
		inline-size: 100%;
		box-sizing: border-box;
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		justify-content: space-between;
		gap: 8px 16px;
		padding: 64px 20px 20px;
		background: linear-gradient(to top, rgb(4 6 12 / 0.92), rgb(4 6 12 / 0.72) 60%, rgb(4 6 12 / 0));
		color: var(--palette-text-inverse);
		overflow-wrap: anywhere;
	}
	.bare .caption {
		background: none;
	}
	.stage h3 {
		font: 500 28px / 36px var(--tech-sans);
	}
	.left {
		display: inline-block;
		padding: 1px 10px;
		border: 1px solid var(--color-action);
		border-radius: 8px;
		color: var(--color-action-ink);
		font: 500 14px / 22px var(--tech-sans);
	}
	.price {
		margin-inline-start: auto;
		text-align: end;
		font: var(--font-label);
	}
	.price bdi {
		display: block;
		font: 800 48px / 1 var(--tech-digits);
		font-variant-numeric: tabular-nums;
	}
	.price bdi.long {
		font-size: 36px;
	}
	.deck {
		display: flex;
		flex-direction: column;
		gap: 16px;
		padding: 16px;
		border-radius: 20px;
		background: var(--palette-surface);
	}
	.lead {
		font: 300 18px / 28px var(--tech-sans);
		overflow-wrap: anywhere;
	}
	.quiet {
		color: var(--color-text-muted);
		font: var(--font-label);
	}
	dl {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 14px 20px;
	}
	dl div {
		padding-block-start: 10px;
		border-block-start: 1px solid var(--palette-border);
		overflow-wrap: anywhere;
	}
	dt {
		color: var(--color-text-muted);
		font: var(--font-label);
	}
	dd {
		margin-block-start: 2px;
		font: var(--font-body-strong);
	}
	.more {
		min-block-size: 56px;
		border: 1px solid var(--palette-border-strong);
		border-radius: 12px;
		background: transparent;
		color: var(--color-text);
		font: var(--font-control);
		cursor: pointer;
	}
	.sheet {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	.sheet img {
		display: block;
		inline-size: 100%;
		aspect-ratio: 4 / 5;
		max-block-size: 55dvh;
		object-fit: cover;
		border-radius: 20px;
	}
	/* From 1024px the chosen room is the stage, with its panel under the list beside it. */
	@media (min-width: 1024px) {
		li {
			display: none;
		}
		li[data-shown] {
			display: contents;
		}
		.stage,
		.stage.bare {
			grid-column: 1;
			grid-row: 1 / span 2;
			align-self: stretch;
			aspect-ratio: auto;
			min-block-size: 640px;
		}
		.stage h3 {
			font: 500 40px / 48px var(--tech-sans);
		}
		.caption {
			padding: 96px 32px 28px;
		}
		.price bdi {
			font-size: 64px;
		}
		.price bdi.long {
			font-size: 48px;
		}
		.deck {
			grid-column: 2;
			grid-row: 2;
			padding: 24px;
		}
	}
</style>
