<script lang="ts">
	import type { Booking } from '#lib/guest/booking.svelte.ts';
	import type { RoomCard } from '#lib/guest/cards.ts';
	import RateList from '#lib/guest/parts/RateList.svelte';
	import RoomFacts from '#lib/guest/parts/RoomFacts.svelte';
	import RoomPhotos from '#lib/guest/parts/RoomPhotos.svelte';

	let { b, card }: { b: Booking; card: RoomCard } = $props();
	const room = $derived(card.type);
	const photo = $derived(room.photos?.[0]);
	const language = $derived([b.locale, b.info.defaultLocale, 'en', ...Object.keys(room.descriptions ?? {})].find((l) => room.descriptions?.[l]));
	const price = $derived(card.from === null ? '' : b.money(card.from));
</script>

<li class="room" data-part="room">
	<div class="photo">
		{#if photo}
			<RoomPhotos {b} photos={room.photos ?? []} />
		{:else}
			<p aria-hidden="true">{room.name}{#if price}<bdi>{price}</bdi>{/if}</p>
		{/if}
	</div>
	<div class="about">
		<div class="title">
			<h3>{room.name}</h3>
			{#if card.left}<strong class="left">{b.t('guest.left', { count: card.left })}</strong>{/if}
		</div>
		{#if language}
			<p class="text" dir="auto">{room.descriptions![language]}</p>
			{#if room.autoDescriptions?.includes(language)}<p class="facts">{b.t('guest.machine')}</p>{/if}
		{/if}
		<RoomFacts {b} type={room} />
	</div>
	<div class="rates" class:long={price.length > 9}>
		<RateList {b} {card} />
	</div>
</li>

<style>
	.room {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		border-block-end: var(--simple-rule);
	}
	.photo p {
		display: flex;
		flex-direction: column;
		justify-content: center;
		box-sizing: border-box;
		aspect-ratio: 4 / 3;
		padding: var(--simple-pad);
		background: var(--simple-sun);
		font: 900 32px / 36px var(--font-family);
		overflow-wrap: anywhere;
	}
	.about,
	.rates {
		display: flex;
		flex-direction: column;
		gap: 8px;
		min-inline-size: 0;
		padding: 20px var(--simple-pad);
	}
	.title {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
	}
	h3 {
		font: 900 26px / 30px var(--font-family);
	}
	.left {
		padding: 2px 8px;
		background: var(--simple-sun);
		border: var(--simple-line);
		white-space: nowrap;
	}
	.facts {
		font-size: var(--font-size-sm);
		line-height: var(--line-height-sm);
		color: var(--color-text-muted);
	}
	.long :global(.buy > p:first-child strong) {
		font-size: 40px !important;
		line-height: 44px !important;
	}
	@media (min-width: 1024px) {
		.room {
			grid-template-columns: 320px minmax(0, 1fr) 360px;
			gap: 32px;
			padding: 32px;
		}
		.photo p {
			aspect-ratio: 1;
		}
		.about,
		.rates {
			padding: 0;
		}
		.rates {
			padding-inline-start: 32px;
			border-inline-start: var(--simple-line);
		}
		.title {
			justify-content: flex-start;
		}
		h3 {
			font-size: 32px;
			line-height: 36px;
		}
		.long :global(.buy > p:first-child strong) {
			font-size: 48px !important;
			line-height: 52px !important;
		}
	}
</style>
