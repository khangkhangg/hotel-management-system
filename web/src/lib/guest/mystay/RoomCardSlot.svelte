<script lang="ts">
	// The "Your room" card (door code, wifi and its QR) on the stay page. The server sends `arrival` only once the
	// identity is checked, the arrival day has come and the hotel's release rule is met, so null shows nothing.
	import ArrivalCard from '#lib/guest/ArrivalCard.svelte';
	import type { Arrival } from '#lib/guest/arrival.ts';

	type Props = { arrival: Arrival | null; t: (key: string, params?: Record<string, string | number>) => string };
	let { arrival, t }: Props = $props();
</script>

{#if arrival}<ArrivalCard {arrival} {t} />{/if}
