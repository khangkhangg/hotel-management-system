<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import GuestFooter from '../../GuestFooter.svelte';
	import ConfirmBar from '../../parts/ConfirmBar.svelte';
	import DetailsForm from '../../parts/DetailsForm.svelte';
	import Notices from '../../parts/Notices.svelte';
	import StatusChip from '../../parts/StatusChip.svelte';
	import StaySummary from '../../parts/StaySummary.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import { below } from '../../narrow.ts';
	import Header from './Header.svelte';
	import Nights from './Nights.svelte';

	let { b }: { b: Booking } = $props();
	const narrow = below(1024);
</script>

<Header {b} />
<main id="main" class="page">
	<Notices {b} />
	{#if b.current}
		<div class="back"><Button variant="quiet" icon={b.dir === 'rtl' ? 'right' : 'left'} onclick={() => (b.step = 'room')}>{b.t('guest.back')}</Button></div>
		{#if b.holdEnded}
			<StatusChip tone="warning" text={b.t('guest.holdEnded')}>
				<Button onclick={() => { b.step = 'room'; b.search(); }}>{b.t('guest.holdAgain')}</Button>
			</StatusChip>
		{:else}
			<p class="muted">{b.t('guest.holdLine')}</p>
		{/if}
		<div class="strip">
			<Nights {b} />
			<StaySummary {b} />
		</div>
		<DetailsForm {b} />
	{/if}
</main>
{#if narrow.current}<ConfirmBar {b} />{/if}
<GuestFooter legal={b.info.legal} slug={b.slug} t={b.t} />

<style>
	main.page {
		max-inline-size: 1232px;
	}
	.back {
		display: flex;
	}
	.back :global(.button) {
		padding-inline: 0;
		color: var(--color-action-ink);
		text-decoration: underline;
		text-underline-offset: 5px;
	}
	.strip {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		align-items: center;
		gap: 16px;
		padding: 20px;
		border-radius: 20px;
		background: var(--palette-surface);
	}
	.strip :global([data-part='summary']) {
		padding: 0;
	}
	@media (min-width: 1024px) {
		.strip {
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
			gap: 48px;
			padding: 32px;
		}
	}
</style>
