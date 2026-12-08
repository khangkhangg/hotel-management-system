<script lang="ts">
	import { tick, untrack } from 'svelte';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import { below } from '../../narrow.ts';
	import { scrollToRooms } from '../../scrollToRooms.ts';
	import Calendar from '../../parts/Calendar.svelte';
	import Stepper from '../../parts/Stepper.svelte';

	let { b, day, onclose }: { b: Booking; day: (iso: string) => string; onclose: () => void } = $props();
	const narrow = below(640);
	const before = untrack(() => [b.from, b.to]);

	// A half-picked range goes back to the old dates, and changed searches are run.
	// A search that is already shown still takes the guest to the rooms.
	async function show() {
		close();
		await tick();
		await scrollToRooms();
	}

	function close() {
		if (b.nights < 1) [b.from, b.to] = before;
		if (!b.searched) b.search();
		onclose();
	}
</script>

<Dialog title={b.t('guest.yourStay')} closeLabel={b.t('guest.close')} full open onclose={close}>
	<div class="sheet" data-part="sheet">
		<div class="dates">
			<p><span>{b.t('guest.arriving')}</span><bdi>{day(b.from)}</bdi></p>
			<p><span>{b.t('guest.leaving')}</span><bdi>{day(b.to)}</bdi></p>
		</div>
		{#if b.nights > 0}<p class="nights">{b.t('guest.nights', { count: b.nights })}</p>{/if}
		<Calendar {b} months={narrow.current ? 1 : 2} />
		<div>
			<Stepper {b} label={b.t('guest.adults')} bind:value={b.adults} min={1} max={16} />
			<Stepper {b} label={b.t('guest.children')} bind:value={b.children} min={0} max={8} />
			<Stepper {b} label={b.t('guest.rooms')} bind:value={b.rooms} min={1} max={4} />
		</div>
		{#each b.ages as age, i (i)}
			<Field label={b.t('guest.childAge', { n: i + 1 })} inputmode="numeric" bind:value={() => age, (v) => b.setAge(i, v)} />
		{/each}
		{#if !b.seller}<Field label={b.t('guest.promo')} bind:value={b.promo} error={b.promoError ? b.t('guest.promo.invalid') : undefined} />{/if}
		<Button block disabled={b.nights < 1} onclick={show}>{b.t('guest.search')}</Button>
	</div>
</Dialog>

<style>
	.sheet {
		display: flex;
		flex-direction: column;
		gap: 24px;
		max-inline-size: 720px;
		margin-inline: auto;
	}
	.dates {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 20px;
	}
	.dates p {
		display: flex;
		flex-direction: column;
		border-block-end: 1px solid var(--color-border);
		font: 400 22px/32px var(--elegant-display);
	}
	.nights {
		margin: 0;
		font: var(--font-control);
		color: var(--color-text-muted);
	}

	.dates span {
		font: var(--font-control);
		color: var(--color-text-muted);
	}
</style>
