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
	import Button from '#lib/ui/Button.svelte';

	let { b }: { b: Booking } = $props();
	const narrow = below(1024);
</script>

<GuestHeader {b} />
<main id="main" class="sheet">
	<Notices {b} />
	{#if b.current}
		<div class="back"><Button variant="quiet" icon={b.dir === 'rtl' ? 'right' : 'left'} onclick={() => (b.step = 'room')}>{b.t('guest.back')}</Button></div>
		{#if b.holdEnded}
			<StatusChip tone="warning" text={b.t('guest.holdEnded')}>
				<Button onclick={() => { b.step = 'room'; b.search(); }}>{b.t('guest.holdAgain')}</Button>
			</StatusChip>
		{:else}
			<p><strong>{b.t('guest.holdLine')}</strong></p>
		{/if}
		<div class="split">
			<div class="receipt"><StaySummary {b} /></div>
			<div class="box">
				<h2>{b.t('guest.step.details')}</h2>
				<DetailsForm {b} />
				{#if !narrow.current && b.missing}<p><strong>{b.missing}</strong></p>{/if}
			</div>
		</div>
	{/if}
</main>
{#if narrow.current}<ConfirmBar {b} />{/if}
<div class="end"><GuestFooter legal={b.info.legal} slug={b.slug} t={b.t} /></div>

<style>
	.sheet {
		display: flex;
		flex-direction: column;
		gap: 12px;
		padding: var(--simple-pad);
		background: var(--simple-sun);
	}
	.back :global(.button) {
		padding-inline: 0;
		text-decoration: underline;
		background: transparent;
	}
	.split {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		align-items: start;
		gap: var(--simple-pad);
		margin-block-start: 8px;
	}
	.receipt {
		min-inline-size: 0;
	}
	.box {
		display: flex;
		flex-direction: column;
		gap: 16px;
		min-inline-size: 0;
		padding: 24px var(--simple-pad);
		background: var(--palette-surface);
		border: var(--simple-line);
	}
	h2 {
		font: 900 30px / 34px var(--font-family);
	}
	.end {
		background: var(--simple-sun);
	}
	.end :global(footer) {
		padding-inline: var(--simple-pad);
		border: 0;
		color: var(--color-text);
	}
	@media (min-width: 1024px) {
		.split {
			grid-template-columns: 360px minmax(0, 1fr);
		}
		h2 {
			font-size: 40px;
			line-height: 44px;
		}
	}
</style>
