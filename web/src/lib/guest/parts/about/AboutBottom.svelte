<script lang="ts">
	// The bottom of the hotel page as one block: stay facts, policies and Find us, on one left edge and one width.
	import type { Booking } from '../../booking.svelte.ts';
	import Policies from './Policies.svelte';
	import StayFacts from './StayFacts.svelte';
	import Visit from './Visit.svelte';

	let { b }: { b: Booking } = $props();
</script>

<div class="bottom" data-part="bottom">
	<StayFacts {b} />
	<div class="pair">
		<Policies {b} />
		<Visit {b} times={false} />
	</div>
</div>

<style>
	.bottom {
		display: flex;
		flex-direction: column;
		gap: var(--space-8);
		box-sizing: border-box;
		inline-size: 100%;
		max-inline-size: var(--bottom-width);
		margin-inline: auto;
		padding: var(--space-8) var(--space-4);
	}
	.bottom:not(:has(:global(section))) {
		display: none;
	}
	.pair {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-8);
		align-items: start;
	}
	.pair:empty {
		display: none;
	}
	@media (min-width: 640px) {
		.bottom {
			padding-inline: var(--space-6);
		}
	}
	/* Policies and a card without a map sit side by side; a map card takes the full row. */
	@media (min-width: 1024px) {
		.pair:not(:has(:global(.with-map))):has(:global(.policies)):has(:global(.visit)) {
			grid-template-columns: minmax(0, 1fr) minmax(0, var(--aside-width));
		}
	}
</style>
