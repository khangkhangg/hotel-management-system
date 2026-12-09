<script lang="ts">
	import GuestFooter from '../../GuestFooter.svelte';
	import Confirmation from '../../parts/Confirmation.svelte';
	import Notices from '../../parts/Notices.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import Header from './Header.svelte';
	import Nights from './Nights.svelte';

	let { b }: { b: Booking } = $props();
</script>

<Header {b} />
<main id="main">
	<Notices {b} />
		<!-- The dates are known only when this device made the search. -->
	{#if b.from && b.to && b.made?.status !== 'cancelled'}
		<div class="strip"><Nights {b} /></div>
	{/if}
	<Confirmation {b} />
</main>
<GuestFooter legal={b.info.legal} slug={b.slug} t={b.t} />

<style>
	main {
		display: flex;
		flex-direction: column;
		gap: 12px;
		max-inline-size: 584px;
		margin-inline: auto;
		padding: 24px 12px 32px;
	}
	.strip {
		padding: 20px;
		border-radius: 20px;
		background: var(--palette-surface);
	}
	@media (min-width: 1024px) {
		main {
			max-inline-size: 624px;
		}
	}
	@media (min-width: 1280px) {
		main {
			max-inline-size: 664px;
		}
	}
</style>
