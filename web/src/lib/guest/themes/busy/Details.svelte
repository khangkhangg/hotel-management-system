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
	import { photoSet, photoSrc } from '../../photos.ts';
	import Header from './Header.svelte';

	let { b }: { b: Booking } = $props();
	const narrow = below(1024);
	const photo = $derived(b.info.roomTypes.find((t) => t.id === b.chosen?.typeId)?.photos?.[0]);
</script>

<Header {b} title />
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
		<div class="split">
			<div>
				{#if photo}<img src={photoSrc(b.slug, photo.id, 800)} srcset={photoSet(b.slug, photo.id)} sizes="(min-width: 1024px) 440px, 100vw" alt={photo.caption} />{/if}
				<StaySummary {b} />
			</div>
			<DetailsForm {b} />
		</div>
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
	.split {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 40px;
		align-items: start;
	}
	img {
		display: block;
		inline-size: 100%;
		aspect-ratio: 440 / 240;
		object-fit: cover;
		border-radius: 4px 4px 0 0;
	}
	@media (min-width: 1024px) {
		.split {
			grid-template-columns: minmax(0, 640px) minmax(0, 440px);
			justify-content: space-between;
			gap: 80px;
		}
		/* The summary stands beside the form, and comes first below 1024px. */
		.split > :first-child {
			order: 2;
		}
	}
</style>
