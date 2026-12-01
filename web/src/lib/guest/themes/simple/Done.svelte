<script lang="ts">
	import type { Booking } from '#lib/guest/booking.svelte.ts';
	import GuestFooter from '#lib/guest/GuestFooter.svelte';
	import Confirmation from '#lib/guest/parts/Confirmation.svelte';
	import GuestHeader from '#lib/guest/parts/GuestHeader.svelte';
	import Notices from '#lib/guest/parts/Notices.svelte';

	let { b }: { b: Booking } = $props();
</script>

<GuestHeader {b} />
<main id="main">
	<Notices {b} />
	<Confirmation {b} />
</main>
<div><GuestFooter legal={b.info.legal} slug={b.slug} t={b.t} /></div>

<style>
	main,
	div {
		background: var(--simple-sun);
	}
	main {
		display: flow-root;
	}
	div :global(footer) {
		padding-inline: var(--simple-pad);
		border: 0;
		color: var(--color-text);
	}
</style>
