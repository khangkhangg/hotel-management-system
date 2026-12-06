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
	import { photoSet, photoSrc } from '#lib/guest/photos.ts';
	import Button from '#lib/ui/Button.svelte';

	let { b }: { b: Booking } = $props();
	const narrow = below(1024);
	const photo = $derived(b.info.roomTypes.find((t) => t.id === b.chosen?.typeId)?.photos?.[0]);
</script>

<main id="main" class="details">
	<div class="head">
		<GuestHeader {b} />
		<div class="pad">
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
			{/if}
		</div>
	</div>
	{#if b.current}
		<div class="stay">
			<div class="still">
				{#if photo}<img src={photoSrc(b.slug, photo.id, 800)} srcset={photoSet(b.slug, photo.id)} sizes="(min-width: 1024px) 50vw, 100vw" alt={photo.caption} />{/if}
				<StaySummary {b} />
			</div>
		</div>
		<div class="form pad">
			<h2>{b.t('guest.step.details')}</h2>
			<DetailsForm {b} />
			{#if !narrow.current && b.why}<p class="missing">{b.why}</p>{/if}
		</div>
	{/if}
</main>
{#if narrow.current}<ConfirmBar {b} />{/if}
<GuestFooter legal={b.info.legal} slug={b.slug} t={b.t} />

<style>
	.details {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		align-content: start;
	}
	.head {
		min-inline-size: 0;
	}
	.pad {
		display: flex;
		flex-direction: column;
		gap: 12px;
		min-inline-size: 0;
		padding: 8px 20px 24px;
	}
	.pad :global(.button.quiet) {
		padding-inline: 0;
		text-decoration: underline;
	}
	h2 {
		font: 600 32px / 38px var(--modern-serif);
	}
	img {
		display: block;
		inline-size: 100%;
		block-size: 120px;
		object-fit: cover;
	}
	.missing {
		text-align: center;
		font-weight: 600;
	}
	@media (min-width: 1024px) {
		.details {
			inline-size: min(1200px, 100% - 64px);
			margin-inline: auto;
			grid-template-columns: minmax(0, 1fr) 360px;
			grid-template-rows: auto 1fr;
			gap: 0 40px;
		}
		.stay {
			grid-column: 2;
			grid-row: 1 / span 2;
			align-self: start;
			position: sticky;
			inset-block-start: calc(var(--guest-header-h, 56px) + 16px);
			background: var(--modern-apricot);
		}
		.still {
			position: static;
		}
		.head,
		.form {
			grid-column: 1;
		}
		.pad {
			padding-inline: 0;
		}
		img {
			block-size: auto;
			aspect-ratio: 4 / 3;
		}
		h2 {
			font-size: 48px;
			line-height: 54px;
		}
	}
	@media (min-width: 1280px) {
		.details {
			grid-template-columns: minmax(0, 1fr) 400px;
		}
	}
</style>
