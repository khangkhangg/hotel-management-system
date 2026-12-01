<script lang="ts">
	import Dialog from '#lib/ui/Dialog.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import type { RoomCard } from '../../cards.ts';
	import { day } from '../../offers.ts';
	import RateList from '../../parts/RateList.svelte';
	import { photoSet, photoSrc } from '../../photos.ts';

	let { b, card, second }: { b: Booking; card: RoomCard; second: boolean } = $props();
	const type = $derived(card.type);
	const photos = $derived(type.photos ?? []);
	const texts = $derived(type.descriptions ?? {});
	const language = $derived([b.locale, b.info.defaultLocale, 'en', ...Object.keys(texts)].find((l) => texts[l]));
	const size = $derived(type.sizeM2 > 0 ? b.t('guest.size', { count: type.sizeM2 }) : '');
	const guests = $derived(b.t('guest.upTo', { count: type.maxGuests }));
	const amenities = $derived(type.amenities.join(', '));
	const facts = $derived(
		[
			['guest.sizeLabel', size],
			['guest.bed', type.beds],
			['guest.guests', guests],
			['guest.inRoom', amenities]
		].filter(([, value]) => value)
	);
	let open = $state(false);
</script>

{#snippet words()}
	{#if language}
		<p class="text" dir="auto">{texts[language]}</p>
		{#if type.autoDescriptions?.includes(language)}<p class="muted">{b.t('guest.machine')}</p>{/if}
	{/if}
{/snippet}

<li class="room" class:bare={!photos.length} data-part="room">
	{#if photos[0]}
		<div class="photo">
			<img
				src={photoSrc(b.slug, photos[0].id, 800)}
				srcset={photoSet(b.slug, photos[0].id)}
				sizes="(min-width: 1024px) 56vw, 100vw"
				alt={photos[0].caption || type.name}
				loading="lazy"
			/>
			{#if second && photos[1]}
				<img class="overlap" data-part="overlap" src={photoSrc(b.slug, photos[1].id, 400)} alt={photos[1].caption} loading="lazy" />
			{/if}
		</div>
	{/if}
	<div class="about">
		<h2>{type.name}</h2>
		{@render words()}
		<p class="muted">{[size, type.beds, guests].filter(Boolean).join(', ')}<br />{amenities}</p>
		<button type="button" class="details" onclick={() => (open = true)}>{b.t('guest.roomDetails')}</button>
		{#if card.left}<p class="left"><strong>{b.t('guest.left', { count: card.left })}</strong></p>{/if}
		<RateList {b} {card} />
	</div>
</li>

{#if open}
	<Dialog title={type.name} closeLabel={b.t('guest.roomDetails.close')} full open onclose={() => (open = false)}>
		<div class="folio" class:bare={!photos.length} data-part="folio">
			{#if photos[0]}
				<img class="large" src={photoSrc(b.slug, photos[0].id, 800)} srcset={photoSet(b.slug, photos[0].id)} sizes="(min-width: 1024px) 46vw, 100vw" alt={photos[0].caption || type.name} loading="lazy" />
			{/if}
			<div class="stack">
				{@render words()}
				<p class="muted"><bdi>{day(b.from, b.locale)}</bdi> → <bdi>{day(b.to, b.locale)}</bdi> · {b.t('guest.nights', { count: b.nights })}{card.left ? ` · ${b.t('guest.left', { count: card.left })}` : ''}</p>
				<dl>
					{#each facts as [label, value] (label)}
						<div><dt>{b.t(label)}</dt><dd>{value}</dd></div>
					{/each}
				</dl>
				<h3>{b.t('guest.rates')}</h3>
				<RateList {b} {card} />
			</div>
		</div>
	</Dialog>
{/if}

<style>
	.room {
		display: flex;
		flex-direction: column;
	}
	.photo {
		position: relative;
		margin-inline-start: 20px;
		aspect-ratio: 4 / 5;
	}
	.photo > img:first-child {
		inline-size: 100%;
		block-size: 100%;
		object-fit: cover;
	}
	.overlap {
		display: none;
	}
	.about {
		display: flex;
		flex-direction: column;
		align-items: stretch;
		padding: 24px 20px 0;
	}
	h2 {
		font: 400 26px/32px var(--elegant-display);
	}
	.about > :global(.text) {
		margin-block: 12px 8px;
	}
	.details {
		align-self: flex-start;
		min-block-size: 44px;
		margin-block: 4px 12px;
		padding: 0;
		border: 0;
		background: none;
		color: var(--color-text);
		font: var(--font-control);
		text-decoration: underline;
		text-underline-offset: 6px;
		cursor: pointer;
	}
	.left {
		text-align: end;
	}
	.bare .about {
		background: var(--color-surface);
		margin-inline: 20px;
		padding: 24px 20px;
	}
	.folio {
		display: grid;
		gap: 24px;
	}
	.large {
		inline-size: 100%;
		aspect-ratio: 4 / 5;
		object-fit: cover;
	}
	dl {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
		column-gap: 32px;
		margin: 0;
		border-block-start: 1px solid var(--color-border);
	}
	dl div {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		padding-block: 10px;
		border-block-end: 1px solid var(--color-border);
	}
	dd {
		margin: 0;
		text-align: end;
	}
	h3 {
		font: 400 28px/36px var(--elegant-display);
	}
	@media (min-width: 1024px) {
		.room {
			flex-direction: row-reverse;
			align-items: center;
		}
		.room:nth-child(even) {
			flex-direction: row;
		}
		.photo {
			flex: 0 0 56.25%;
			margin: 0;
		}
		.about {
			flex: 1;
			max-inline-size: 408px;
			margin-inline: auto;
		}
		h2 {
			font-size: 32px;
			line-height: 40px;
		}
		.overlap {
			display: block;
			position: absolute;
			inset-block-end: 80px;
			inset-inline-end: -120px;
			inline-size: 240px;
			aspect-ratio: 4 / 5;
			object-fit: cover;
		}
		.room:nth-child(odd) .overlap {
			inset-inline: -120px auto;
		}
		.folio:not(.bare) {
			grid-template-columns: 46% 1fr;
			gap: 72px;
			align-items: start;
		}
		.large {
			aspect-ratio: 2 / 3;
		}
	}
</style>
