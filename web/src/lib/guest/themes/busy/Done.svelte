<script lang="ts">
	import GuestFooter from '../../GuestFooter.svelte';
	import Confirmation from '../../parts/Confirmation.svelte';
	import Notices from '../../parts/Notices.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import Header from './Header.svelte';

	let { b }: { b: Booking } = $props();
</script>

<Header {b} title />
<main id="main">
	<Notices {b} />
	<Confirmation {b} />
</main>
<GuestFooter legal={b.info.legal} slug={b.slug} t={b.t} />

<style>
	main {
		max-inline-size: 560px;
		margin-inline: auto;
		padding-block-end: 32px;
	}
	@media (min-width: 1024px) {
		main {
			max-inline-size: 600px;
		}
	}
	@media (min-width: 1280px) {
		main {
			max-inline-size: 640px;
		}
	}
</style>
