<script lang="ts">
	import { untrack } from 'svelte';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import type { Booking } from '../booking.svelte.ts';
	import { direction } from '../locale.ts';
	import { guestDay } from '../monthly.ts';
	import Calendar from './Calendar.svelte';
	import Stepper from './Stepper.svelte';

	/**
	 * A bottom sheet with a calendar. With `b` and `onsearch` it is the whole stay search (dates, guests, promo).
	 * Without `b` it only picks dates from `from` and `to`, hands them to `onchange` and closes. `single` picks one date.
	 */
	type Props = {
		b?: Booking;
		open?: boolean;
		onsearch?: () => void;
		from?: string;
		to?: string;
		locale?: string;
		t?: (key: string, params?: Record<string, string | number>) => string;
		single?: boolean;
		title?: string;
		onchange?: (from: string, to: string) => void;
	};
	let { b: booking, open = $bindable(false), onsearch, from = '', to = '', locale = 'en', t, single = false, title, onchange }: Props = $props();

	// shortcut: a plain object stands in for Booking, because Calendar only reads these fields; replace if Calendar needs more.
	const local = $state({ from: untrack(() => from), to: untrack(() => to), locale: untrack(() => locale), dir: direction(untrack(() => locale)), t: untrack(() => t), info: { today: new Date().toISOString().slice(0, 10) } });
	const b = (booking ?? local) as unknown as Booking;
	// Before the calendar mounts, so it opens on the right month.
	$effect.pre(() => {
		if (open && !booking) [local.from, local.to] = [from, to || from];
	});

	function submit(event: SubmitEvent) {
		event.preventDefault();
		open = false;
		onsearch?.();
	}

	// Closing after a change searches again, so the rooms never stay empty.
	function close() {
		open = false;
		if (onsearch && !b.searched) b.search();
	}

	function picked() {
		onchange?.(local.from, local.to);
		open = false;
	}
</script>

{#if open}
	<Dialog title={title ?? b.t('guest.yourStay')} closeLabel={b.t('guest.close')} bind:open onclose={close}>
		<form data-sheet="stay" data-opens="up" onsubmit={submit}>
			{#if !single}
				<p class="ends">
					<span><span class="label">{b.t('guest.arrive')}</span><bdi>{b.from ? guestDay(b.from, b.locale) : ""}</bdi></span>
					<span><span class="label">{b.t('guest.leave')}</span><bdi>{b.to ? guestDay(b.to, b.locale) : ""}</bdi></span>
				</p>
				{#if b.nights > 0}<p class="muted">{b.t('guest.nights', { count: b.nights })}</p>{/if}
			{/if}
			<Calendar {b} months={2} {single} onpick={booking ? undefined : picked} />
			{#if booking}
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
			{/if}
		</form>
	</Dialog>
{/if}

<style>
	form {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
	p {
		margin: 0;
	}
	.ends {
		display: flex;
		gap: var(--space-2);
	}
	.ends > span {
		flex: 1;
		display: flex;
		flex-direction: column;
		padding: var(--space-2) var(--space-3);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		font: var(--font-weight-medium) var(--font-size-lg) / var(--line-height-lg) var(--font-heading);
	}
	.counts {
		display: grid;
		gap: var(--space-2) var(--space-8);
	}
	/* The button stays in reach while the months scroll. */
	.go {
		position: sticky;
		inset-block-end: calc(-1 * var(--space-6));
		margin-block-end: calc(-1 * var(--space-6));
		padding-block: var(--space-3) var(--space-6);
		background: var(--color-surface);
	}
	@media (min-width: 640px) {
		.counts {
			grid-template-columns: repeat(auto-fit, minmax(var(--date-col-min), 1fr));
		}
	}
	.label {
		font: var(--font-label);
		color: var(--color-text-muted);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
