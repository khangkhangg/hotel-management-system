<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import GuestFooter from '../../GuestFooter.svelte';
	import { below } from '../../narrow.ts';
	import ConfirmBar from '../../parts/ConfirmBar.svelte';
	import DetailsForm from '../../parts/DetailsForm.svelte';
	import GuestHeader from '../../parts/GuestHeader.svelte';
	import Notices from '../../parts/Notices.svelte';
	import StatusChip from '../../parts/StatusChip.svelte';
	import StaySummary from '../../parts/StaySummary.svelte';
	import Mark from './Mark.svelte';

	let { b }: { b: Booking } = $props();
	const narrow = below(1024);
</script>

<GuestHeader {b}>
	{#snippet brand()}<h1>{b.info.name}</h1>{/snippet}
	{#snippet links()}<span class="mark-centre"><Mark {b} /></span>{/snippet}
</GuestHeader>
<main id="main" class="screen">
	<div class="head">
		<Notices {b} />
		{#if b.current}
			<div><Button variant="quiet" icon={b.dir === 'rtl' ? 'right' : 'left'} onclick={() => (b.step = 'room')}>{b.t('guest.back')}</Button></div>
			{#if b.holdEnded}
				<StatusChip tone="warning" text={b.t('guest.holdEnded')}>
					<Button onclick={() => { b.step = 'room'; b.search(); }}>{b.t('guest.holdAgain')}</Button>
				</StatusChip>
			{:else}
				<p>{b.t('guest.holdLine')}</p>
			{/if}
			<p class="muted">{b.t('guest.stepOf', { n: 2, total: 3 })}{b.t('guest.comma')}{b.t('guest.step.details')}. {b.t('guest.next', { step: b.t('guest.step.done') })}</p>
			<h2>{b.t('guest.step.details')}</h2>
		{/if}
	</div>
	{#if b.current}
		<div class="slip"><StaySummary {b} /></div>
		<div class="form"><DetailsForm {b} /></div>
	{/if}
</main>
{#if narrow.current}<ConfirmBar {b} />{/if}
<GuestFooter legal={b.info.legal} slug={b.slug} t={b.t} />

<style>
	.screen {
		display: grid;
		gap: 24px;
		padding: 16px 20px 72px;
	}
	.head {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	h2 {
		font: 400 28px/36px var(--elegant-display);
	}
	@media (min-width: 1024px) {
		.screen {
			grid-template-columns: minmax(0, 520px) minmax(0, 400px);
			grid-template-rows: auto 1fr;
			justify-content: center;
			column-gap: clamp(24px, 6vw, 144px);
			padding-block-start: 48px;
		}
		.head {
			grid-area: 1 / 1;
		}
		.form {
			grid-area: 2 / 1;
		}
		.slip {
			grid-area: 1 / 2 / span 2;
			position: sticky;
			inset-block-start: 24px;
			align-self: start;
		}
		h2 {
			font-size: 40px;
			line-height: 48px;
		}
	}
</style>
