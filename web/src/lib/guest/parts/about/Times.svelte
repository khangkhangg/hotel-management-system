<script lang="ts">
	// The check-in and check-out times, short enough to sit under the stay bar.
	import type { Booking } from '../../booking.svelte.ts';
	import { hoursText } from '../../visit.ts';

	let { b }: { b: Booking } = $props();
	const h = $derived(hoursText(b.info.checkIn, b.info.visit?.checkOut ?? ''));
</script>

{#if b.isDefaultStay}
	<p class="times" data-part="default-dates">{b.t('guest.defaultDates')}</p>
{/if}

{#if h.checkIn || h.checkOut}
	<p class="times" data-part="times">
		{#if h.checkIn}{b.t('guest.checkinLabel')} <bdi>{h.checkIn}</bdi>{/if}
		{#if h.checkIn && h.checkOut} · {/if}
		{#if h.checkOut}{b.t('guest.checkoutLabel')} <bdi>{h.checkOut}</bdi>{/if}
	</p>
{/if}

<style>
	.times {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-body);
	}
</style>
