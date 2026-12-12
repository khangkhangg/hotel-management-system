<script lang="ts">
	import type { Booking } from '../booking.svelte.ts';
	import type { RoomType } from '../types.ts';

	let { b, type }: { b: Booking; type: RoomType } = $props();
	const chips = $derived([b.bedText(type.beds), type.sizeM2 > 0 ? b.t('guest.size', { count: type.sizeM2 }) : '', b.t('guest.upTo', { count: type.maxGuests }), ...type.amenities.map(b.amenity)].filter(Boolean));
</script>

{#if chips.length}
	<ul class="facts" data-part="room-facts">
		{#each chips as chip}<li><bdi>{chip}</bdi></li>{/each}
	</ul>
{/if}

<style>
	.facts { display: flex; flex-wrap: wrap; gap: var(--space-1); margin: 0; padding: 0; list-style: none; }
	li { padding: var(--space-1) var(--space-2); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-md); font-size: var(--font-size-sm); line-height: var(--line-height-sm); color: var(--color-text-muted); }
</style>
