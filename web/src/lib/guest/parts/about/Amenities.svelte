<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';

	let { b }: { b: Booking } = $props();
</script>

{#if b.info.site.amenities.length}
	<h3>{b.t('guest.amenities')}</h3>
	<ul class="amenities">
		{#each b.info.site.amenities as a (a)}<li>{b.t(`amenity.${a}`)}</li>{/each}
	</ul>
{/if}

<style>
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	li {
		padding: var(--space-1) var(--space-3);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-full);
	}
</style>
