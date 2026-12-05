<script lang="ts">
	import { untrack } from 'svelte';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import Calendar from '../../parts/Calendar.svelte';
	import Stepper from '../../parts/Stepper.svelte';

	let { b, onclose }: { b: Booking; onclose: () => void } = $props();
	const before = untrack(() => [b.from, b.to]);
	const format = (iso: string, options: Intl.DateTimeFormatOptions) =>
		iso ? new Intl.DateTimeFormat(b.locale, { ...options, timeZone: 'UTC' }).format(new Date(`${iso}T00:00:00Z`)) : '';

	// A half-picked range goes back to the old dates, and changed searches are run.
	function close() {
		if (b.nights < 1) [b.from, b.to] = before;
		if (!b.searched) b.search();
		onclose();
	}
</script>

{#snippet point(label: string, iso: string)}
	<p class="point">
		<span>{label}</span>
		<bdi class="number">{format(iso, { day: 'numeric' })}</bdi>
		<bdi>{[format(iso, { weekday: 'short' }), format(iso, { month: 'short' })].filter(Boolean).join(', ')}</bdi>
	</p>
{/snippet}

<Dialog title={b.t('guest.chooseDates')} closeLabel={b.t('guest.close')} full open onclose={close}>
	<div class="sheet" data-part="sheet">
		<div class="points">
			{@render point(b.t('guest.arrive'), b.from)}
			<p class="nights">{b.nights > 0 ? b.t('guest.nights', { count: b.nights }) : ''}</p>
			{@render point(b.t('guest.leave'), b.to)}
		</div>
		<Calendar {b} months={2} />
		<div>
			<Stepper {b} label={b.t('guest.adults')} bind:value={b.adults} min={1} max={16} />
			<Stepper {b} label={b.t('guest.children')} bind:value={b.children} min={0} max={8} />
			<Stepper {b} label={b.t('guest.rooms')} bind:value={b.rooms} min={1} max={4} />
		</div>
		{#each b.ages as age, i (i)}
			<Field label={b.t('guest.childAge', { n: i + 1 })} inputmode="numeric" bind:value={() => age, (v) => b.setAge(i, v)} />
		{/each}
		{#if !b.seller}<Field label={b.t('guest.promo')} bind:value={b.promo} error={b.promoError ? b.t('guest.promo.invalid') : undefined} />{/if}
		<div class="go"><Button block disabled={b.nights < 1} onclick={close}>{b.t('guest.seeRooms')}</Button></div>
	</div>
</Dialog>

<style>
	.sheet {
		display: flex;
		flex-direction: column;
		gap: 24px;
		max-inline-size: 420px;
		margin-inline: auto;
	}
	.points {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 8px;
	}
	.point {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		inline-size: 112px;
		block-size: 112px;
		border: 1px solid var(--color-text);
		border-radius: 50%;
		font: var(--font-body);
	}
	.point:first-child {
		background: var(--color-action);
		border-color: var(--color-action);
		color: var(--color-action-text);
	}
	.number {
		font: 500 36px/1.1 var(--retreat-display);
	}
	.nights {
		font: italic 500 24px/32px var(--retreat-display);
	}
	.go {
		position: sticky;
		inset-block-end: 0;
	}
</style>
