<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';
	import GuestFooter from '../../GuestFooter.svelte';
	import Confirmation from '../../parts/Confirmation.svelte';
	import Notices from '../../parts/Notices.svelte';
	import Top from './Top.svelte';

	let { b }: { b: Booking } = $props();
</script>

<Top {b} />
<main id="main">
	<Notices {b} />
	<Confirmation {b} />
</main>
<GuestFooter legal={b.info.legal} slug={b.slug} t={b.t} />

<style>
	main {
		display: flex;
		flex-direction: column;
		gap: 16px;
		max-inline-size: 560px;
		margin-inline: auto;
		padding: 8px 16px 72px;
	}
	@media (min-width: 1024px) {
		main { max-inline-size: 1180px; }
	}
</style>
