<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import type { RoomCard } from '../../cards.ts';
	import RateList from '../../parts/RateList.svelte';
	import { photoSet, photoSrc } from '../../photos.ts';

	let { b, card }: { b: Booking; card: RoomCard } = $props();
	const id = $props.id();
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
	let opener = $state<HTMLButtonElement>();

	function close() {
		open = false;
		opener?.focus();
	}
</script>

<li class="room" data-part="room">
	<div class="band">
		<div class="arch">
			{#if photos[0]}
				<img src={photoSrc(b.slug, photos[0].id, 800)} srcset={photoSet(b.slug, photos[0].id)} sizes="(min-width: 1024px) 560px, 100vw" alt={photos[0].caption || type.name} loading="lazy" />
			{:else}
				<span aria-hidden="true">{type.name}</span>
			{/if}
		</div>
		<div class="about">
			<h2>{type.name}</h2>
			{#if language}
				<p class="text" dir="auto">{texts[language]}</p>
				{#if type.autoDescriptions?.includes(language)}<p class="muted">{b.t('guest.machine')}</p>{/if}
			{/if}
			<p class="muted">{[size, type.beds, guests].filter(Boolean).join(', ')}<br />{amenities}</p>
			<button bind:this={opener} type="button" class="details" aria-expanded={open} aria-controls={id} onclick={() => (open = !open)}>{b.t('guest.roomDetails')}</button>
			{#if card.left}<p class="left"><strong>{b.t('guest.left', { count: card.left })}</strong></p>{/if}
			<RateList {b} {card} />
		</div>
	</div>
	<div {id}>
		{#if open}
			<div class="more">
				<dl>
					{#each facts as [label, value] (label)}
						<div><dt>{b.t(label)}</dt><dd>{value}</dd></div>
					{/each}
				</dl>
				{#each photos.slice(1) as photo (photo.id)}
					<img src={photoSrc(b.slug, photo.id, 800)} srcset={photoSet(b.slug, photo.id)} sizes="(min-width: 1024px) 560px, 100vw" alt={photo.caption || type.name} loading="lazy" />
				{/each}
				<button type="button" class="close" onclick={close}>{b.t('guest.roomDetails.close')} <Icon name="close" /></button>
			</div>
		{/if}
	</div>
</li>

<style>
	.room {
		background: var(--color-page);
		padding: 44px 16px;
	}
	.room:nth-child(even) {
		background: var(--color-surface);
	}
	.band {
		display: flex;
		flex-direction: column;
		gap: 24px;
	}
	.arch {
		display: flex;
		align-items: center;
		justify-content: center;
		aspect-ratio: 4 / 5;
		overflow: hidden;
		/* A half circle on top of a 4:5 box. Huge radii would shrink the 32px corners with them. */
		border-radius: 50% 50% 32px 32px / 40% 40% 32px 32px;
		background: var(--retreat-water);
		text-align: center;
		font: italic 500 40px/48px var(--retreat-display);
		overflow-wrap: anywhere;
	}
	.arch img {
		inline-size: 100%;
		block-size: 100%;
		object-fit: cover;
	}
	.about {
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
	}
	h2 {
		font: 500 32px/36px var(--retreat-display);
	}
	.text {
		margin-block: 12px 8px;
		font-size: 17px;
		line-height: 27px;
	}
	.details {
		align-self: flex-start;
		min-block-size: 44px;
		margin-block: 4px 16px;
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
		align-self: flex-end;
		margin-block-end: 8px;
		padding-inline: 14px;
		border: 1px solid var(--color-text);
		border-radius: 999px;
	}
	.more {
		display: flex;
		flex-direction: column;
		gap: 24px;
		margin-block-start: 32px;
	}
	.more img {
		inline-size: 100%;
		aspect-ratio: 4 / 3;
		object-fit: cover;
		border-radius: 32px;
	}
	dl {
		margin: 0;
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
	.close {
		align-self: flex-start;
		display: inline-flex;
		align-items: center;
		gap: 12px;
		min-block-size: 52px;
		padding-inline: 28px;
		border: 1px solid var(--color-text);
		border-radius: 999px;
		background: none;
		color: var(--color-text);
		font: var(--font-control);
		cursor: pointer;
	}
	@media (min-width: 1024px) {
		.room {
			padding: 80px 120px;
		}
		.band {
			flex-direction: row;
			align-items: center;
			justify-content: space-between;
			gap: 80px;
		}
		.room:nth-child(even) .band {
			flex-direction: row-reverse;
		}
		.arch {
			flex: 0 1 560px;
		}
		.about {
			flex: 0 1 520px;
		}
		h2 {
			font-size: 44px;
			line-height: 48px;
		}
		.text {
			font-size: 19px;
			line-height: 30px;
		}
		.more {
			max-inline-size: 960px;
			margin-inline: auto;
		}
	}
</style>
