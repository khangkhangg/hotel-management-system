<script lang="ts">
	import type { Booking } from '#lib/guest/booking.svelte.ts';
	import GuestFooter from '#lib/guest/GuestFooter.svelte';
	import { below } from '#lib/guest/narrow.ts';
	import ConfirmBar from '#lib/guest/parts/ConfirmBar.svelte';
	import DetailsForm from '#lib/guest/parts/DetailsForm.svelte';
	import GuestHeader from '#lib/guest/parts/GuestHeader.svelte';
	import Notices from '#lib/guest/parts/Notices.svelte';
	import StatusChip from '#lib/guest/parts/StatusChip.svelte';
	import StaySummary from '#lib/guest/parts/StaySummary.svelte';
	import Steps from '#lib/guest/parts/Steps.svelte';
	import Button from '#lib/ui/Button.svelte';

	let { b }: { b: Booking } = $props();
	const narrow = below(1024);
</script>

<GuestHeader {b} />
<Steps {b} />
<main id="main" class="page">
	<Notices {b} />
	{#if b.current}
		<div class="row"><Button variant="quiet" icon={b.dir === 'rtl' ? 'right' : 'left'} onclick={() => (b.step = 'room')}>{b.t('guest.back')}</Button></div>
		{#if b.holdEnded}
			<StatusChip tone="warning" text={b.t('guest.holdEnded')}>
				<Button onclick={() => { b.step = 'room'; b.search(); }}>{b.t('guest.holdAgain')}</Button>
			</StatusChip>
		{:else}
			<p class="muted">{b.t('guest.holdLine')}</p>
		{/if}
		<div class="split">
			<StaySummary {b} />
			<DetailsForm {b} />
		</div>
	{/if}
</main>
{#if narrow.current}<ConfirmBar {b} />{/if}
<GuestFooter legal={b.info.legal} slug={b.slug} t={b.t} />

<style>
	.split {
		display: grid;
		gap: var(--space-6);
		align-items: start;
	}
	@media (min-width: 1024px) {
		.split {
			grid-template-columns: minmax(0, 1fr) 360px;
			gap: 40px;
		}
		/* The summary stands beside the form. */
		.split > :global(:first-child) {
			order: 2;
		}
	}
	@media (min-width: 1280px) {
		.split {
			grid-template-columns: minmax(0, 1fr) 400px;
		}
	}
</style>
