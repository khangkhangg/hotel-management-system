<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import GuestFooter from '../../GuestFooter.svelte';
	import { below } from '../../narrow.ts';
	import ConfirmBar from '../../parts/ConfirmBar.svelte';
	import DetailsForm from '../../parts/DetailsForm.svelte';
	import Notices from '../../parts/Notices.svelte';
	import StatusChip from '../../parts/StatusChip.svelte';
	import StaySummary from '../../parts/StaySummary.svelte';
	import { photoSrc } from '../../photos.ts';
	import Top from './Top.svelte';

	let { b }: { b: Booking } = $props();
	const narrow = below(1024);
	const photo = $derived(b.info.roomTypes.find((t) => t.id === b.chosen?.typeId)?.photos?.[0]);
</script>

<Top {b} />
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
		<div class="arch">
			{#if photo}<img src={photoSrc(b.slug, photo.id, 800)} alt={photo.caption || b.typeName} />{/if}
			<StaySummary {b} />
		</div>
		<div class="form"><DetailsForm {b} /></div>
	{/if}
</main>
{#if narrow.current}<ConfirmBar {b} />{/if}
<GuestFooter legal={b.info.legal} slug={b.slug} t={b.t} />

<style>
	.screen {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 24px;
		padding: 16px 16px 72px;
	}
	.head {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.head :global(.button.quiet) {
		margin-inline-start: -28px;
	}
	h2 {
		font: 500 38px/42px var(--retreat-display);
	}
	/* The square is for a room photo; without one the arch only wraps the stay line. */
	.arch:has(img) {
		aspect-ratio: 1 / 1;
	}
	.arch {
		display: flex;
		flex-direction: column;
		align-items: center;
		padding: 24px 12px 12px;
		border-radius: var(--retreat-arch);
		background: var(--retreat-water);
	}
	/* The curve is wide on a phone, so it stays low enough to clear the picture and the words. */
	@media (max-width: 1023px) {
		.arch {
			border-radius: var(--retreat-arch);
		}
		.arch {
			inline-size: 100%;
			max-inline-size: 440px;
			margin-inline: auto;
		}
		.form {
			inline-size: 100%;
			max-inline-size: 560px;
			margin-inline: auto;
		}
	}
	img {
		inline-size: 80%;
		block-size: 240px;
		object-fit: cover;
		border-radius: var(--radius-md);
	}
	.arch > :global(aside) {
		align-self: stretch;
	}
	@media (min-width: 1024px) {
		.screen {
			grid-template-columns: minmax(0, 440px) minmax(0, 560px);
			grid-template-rows: auto 1fr;
			justify-content: center;
			column-gap: clamp(24px, 6vw, 120px);
		}
		.arch {
			grid-area: 1 / 1 / span 2;
			position: sticky;
			inset-block-start: 24px;
			align-self: start;
			padding: 32px 32px 16px;
		}
		img {
			inline-size: 80%;
			block-size: 320px;
		}
		.head {
			grid-area: 1 / 2;
		}
		.form {
			grid-area: 2 / 2;
		}
		h2 {
			font-size: 64px;
			line-height: 68px;
		}
	}
</style>
