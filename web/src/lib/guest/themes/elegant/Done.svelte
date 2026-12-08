<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';
	import GuestFooter from '../../GuestFooter.svelte';
	import Confirmation from '../../parts/Confirmation.svelte';
	import GuestHeader from '../../parts/GuestHeader.svelte';
	import Notices from '../../parts/Notices.svelte';
	import Mark from './Mark.svelte';

	let { b }: { b: Booking } = $props();
</script>

<GuestHeader {b}>
	{#snippet brand()}<p class="wordmark">{b.info.name}</p>{/snippet}
	{#snippet links()}<span class="mark-centre"><Mark {b} /></span>{/snippet}
</GuestHeader>
<main id="main">
	<Notices {b} />
	<Confirmation {b} heading="h1" />
</main>
<GuestFooter legal={b.info.legal} slug={b.slug} t={b.t} />

<style>
	main {
		display: flex;
		flex-direction: column;
		gap: 16px;
		max-inline-size: 520px;
		margin-inline: auto;
		padding: 20px 20px 72px;
	}
</style>
