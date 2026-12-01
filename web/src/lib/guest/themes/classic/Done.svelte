<script lang="ts">
	import type { Booking } from '#lib/guest/booking.svelte.ts';
	import GuestFooter from '#lib/guest/GuestFooter.svelte';
	import Confirmation from '#lib/guest/parts/Confirmation.svelte';
	import GuestHeader from '#lib/guest/parts/GuestHeader.svelte';
	import Notices from '#lib/guest/parts/Notices.svelte';
	import Steps from '#lib/guest/parts/Steps.svelte';

	let { b }: { b: Booking } = $props();
</script>

<GuestHeader {b} />
<Steps {b} />
<main id="main" class="page">
	<Notices {b} />
	<Confirmation {b} />
</main>
<GuestFooter legal={b.info.legal} slug={b.slug} t={b.t} />
