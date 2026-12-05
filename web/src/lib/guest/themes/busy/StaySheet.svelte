<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Calendar from '../../parts/Calendar.svelte';
	import Stepper from '../../parts/Stepper.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import { day } from './dates.ts';

	let { b, open = $bindable(false), onsearch }: { b: Booking; open?: boolean; onsearch: () => void } = $props();

	function submit(event: SubmitEvent) {
		event.preventDefault();
		open = false;
		onsearch();
	}
	// Closing after a change searches again, so the rooms never stay empty.
	const close = () => {
		if (!b.searched) b.search();
	};
</script>

{#if open}
	<Dialog title={b.t('guest.yourStay')} closeLabel={b.t('guest.close')} bind:open onclose={close}>
		<form data-sheet="stay" data-opens="up" onsubmit={submit}>
			<p class="ends">
				<span><span class="label">{b.t('guest.arrive')}</span><bdi>{day(b, b.from)}</bdi></span>
				<span><span class="label">{b.t('guest.leave')}</span><bdi>{day(b, b.to)}</bdi></span>
			</p>
			{#if b.nights > 0}<p class="muted">{b.t('guest.nights', { count: b.nights })}</p>{/if}
			<Calendar {b} months={2} />
			<div class="counts">
				<Stepper {b} label={b.t('guest.adults')} bind:value={b.adults} min={1} max={16} />
				<Stepper {b} label={b.t('guest.children')} bind:value={b.children} min={0} max={8} />
				{#each b.ages as age, i (i)}
					<Field label={b.t('guest.childAge', { n: i + 1 })} inputmode="numeric" bind:value={() => age, (v) => b.setAge(i, v)} />
				{/each}
				<Stepper {b} label={b.t('guest.rooms')} bind:value={b.rooms} min={1} max={4} />
			</div>
			{#if !b.seller}<Field label={b.t('guest.promo')} bind:value={b.promo} error={b.promoError ? b.t('guest.promo.invalid') : undefined} />{/if}
			<div class="go"><Button type="submit" block disabled={b.busy || b.nights < 1}>{b.t('guest.search')}</Button></div>
		</form>
	</Dialog>
{/if}

<style>
	form {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	p {
		margin: 0;
	}
	.ends {
		display: flex;
		gap: 8px;
	}
	.ends > span {
		flex: 1;
		display: flex;
		flex-direction: column;
		padding: 8px 12px;
		border: 1px solid var(--palette-border-strong);
		border-radius: 4px;
		font: 500 22px / 30px var(--busy-serif);
	}
	.counts {
		display: grid;
		gap: 8px 32px;
	}
	/* The button stays in reach while the months scroll. */
	.go {
		position: sticky;
		inset-block-end: -20px;
		margin-block-end: -20px;
		padding-block: 12px 20px;
		background: var(--color-surface);
	}
	@media (min-width: 640px) {
		.counts {
			grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
		}
	}
	.label {
		font: var(--font-label);
		color: var(--color-text-muted);
	}
</style>
