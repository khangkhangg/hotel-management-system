<script lang="ts">
	import type { Booking } from '../booking.svelte.ts';
	import type { RoomCard } from '../cards.ts';
	import { photoSet, photoSrc } from '../photos.ts';

	let { b, card }: { b: Booking; card: RoomCard } = $props();
	const texts = $derived(card.type.descriptions ?? {});
	const language = $derived([b.locale, b.info.defaultLocale, 'en', ...Object.keys(texts)].find((l) => texts[l]));
	const more = $derived((card.type.photos ?? []).slice(1));
	let open = $state(false);
</script>

{#if language || more.length}
	<details data-part="room-details" bind:open>
		<summary>{b.t('guest.roomDetails')}</summary>
		<div class="stack">
			{#if language}
				<p class="text" dir="auto">{texts[language]}</p>
				{#if card.type.autoDescriptions?.includes(language)}<p class="muted">{b.t('guest.machine')}</p>{/if}
			{/if}
			{#if open}
				{#each more as ph (ph.id)}
					<img src={photoSrc(b.slug, ph.id, 800)} srcset={photoSet(b.slug, ph.id)} sizes="100vw" width={ph.width || undefined} height={ph.height || undefined} alt={ph.caption} loading="lazy" />
				{/each}
			{/if}
		</div>
	</details>
{/if}

<style>
	img {
		inline-size: 100%;
		block-size: auto;
	}
</style>
