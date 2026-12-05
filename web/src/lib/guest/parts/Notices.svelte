<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import type { Booking } from '../booking.svelte.ts';
	import { guestDay } from '../monthly.ts';
	import StatusChip from './StatusChip.svelte';

	let { b }: { b: Booking } = $props();
	const room = $derived(b.step === 'room');
	const noPrices = $derived(b.searched && !b.tooLong && b.info.roomTypes.length > 0 && b.cards.length === 0);
</script>

<div class="stack" data-part="notices">
	{#if b.preview}<StatusChip tone="info" text={b.t('guest.previewOff')} />{/if}
	{#if b.offline}
		<StatusChip tone="offline" text={b.t('guest.offline')}>
			<Button variant="secondary" onclick={b.retry}>{b.t('guest.tryAgain')}</Button>
		</StatusChip>
	{/if}
	{#if room}
		{#if b.moved}<StatusChip tone="info" text={b.t('guest.datesMoved', { from: guestDay(b.from, b.locale), to: guestDay(b.to, b.locale) })} />{/if}
	{#if b.error}<StatusChip tone="error" text={b.error} />{/if}
		{#if b.adultsCapped}<p class="muted" role="status">{b.t('guest.adultsCapped', { count: Math.max(...b.info.roomTypes.map((x) => x.maxGuests ?? 0)) })}</p>{/if}
		{#if b.searched && b.limits}
			{#if b.tooLong}<p role="status">{b.t('monthly.tooLong', { count: b.limits.maxNights })} <bdi>{[b.info.legal.phone, b.info.legal.email].filter(Boolean).join(' · ')}</bdi></p>
			{:else if b.nights < b.limits.minNights}<p class="muted">{b.t('monthly.short', { count: b.limits.minNights })}</p>
			{:else if b.nRooms > 1}<p role="status">{b.t('monthly.oneRoom')}</p>
			{/if}
		{/if}
		{#if b.info.roomTypes.length === 0}<p class="muted">{b.t('guest.empty')}</p>{/if}
		{#if noPrices}
			<div class="card">
				<p role="status">{b.t('guest.noPrices')}</p>
				<div class="row"><Button variant="secondary" onclick={b.nextDates}>{b.t('guest.otherDates')}</Button></div>
				{#if b.info.legal.phone}<p><a href={`tel:${b.info.legal.phone.replace(/[^+\d]/g, '')}`}><bdi>{b.info.legal.phone}</bdi></a></p>{/if}
				{#if b.info.legal.email}<p><a href={`mailto:${b.info.legal.email}`}><bdi>{b.info.legal.email}</bdi></a></p>{/if}
			</div>
		{/if}
		{#if b.lastRoomGone || b.allSoldOut}<div class="row"><Button variant="secondary" onclick={b.nextDates}>{b.t('guest.nextDates')}</Button></div>{/if}
		{#if b.promoError}<div class="row promo-note"><StatusChip tone="warning" text={b.t('guest.promo.invalid')} /><Button variant="secondary" onclick={b.removePromo}>{b.t('guest.promo.remove')}</Button></div>{/if}
		{#if b.noNextDates}<p role="status">{b.t('guest.nextDates.none')}</p>{/if}
		{#if b.allSoldOut}
			<section class="card" aria-label={b.t('guest.waitlist.title')}>
				<h2>{b.t('guest.waitlist.title')}</h2>
				{#if b.wlDone}
					<p role="status">{b.t('guest.waitlist.done')}</p>
				{:else}
					<form class="stack" onsubmit={b.joinWaitlist}>
						<Field label={b.t('guest.name')} bind:value={b.wlName} />
						<Field label={b.t('guest.email')} type="email" bind:value={b.wlEmail} />
						<Button type="submit" disabled={b.busy || b.preview}>{b.t('guest.waitlist.join')}</Button>
					</form>
				{/if}
			</section>
		{/if}
	{/if}
</div>

<style>
	/* Svelte leaves blank text behind, so :empty would not match. */
	div[data-part='notices']:not(:has(*)) {
		display: none;
	}
	a {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
		color: var(--color-action-ink);
	}
	/* From 640px the promo field is on the page and shows this itself. */
	@media (min-width: 640px) {
		.promo-note {
			display: none;
		}
	}
</style>
