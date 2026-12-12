<script lang="ts">
	import { tick, untrack } from 'svelte';
	import Button from '#lib/ui/Button.svelte';
	import { addDays, type Booking } from '../booking.svelte.ts';

	let { b, months, single = false, onpick }: { b: Booking; months: 1 | 2; single?: boolean; onpick?: () => void } = $props();
	const today = $derived(b.info.today ?? new Date().toISOString().slice(0, 10));
	const monthOf = (iso: string, plus = 0) => {
		const d = new Date(`${iso.slice(0, 7)}-01T00:00:00Z`);
		d.setUTCMonth(d.getUTCMonth() + plus);
		return d.toISOString().slice(0, 7);
	};
	let focused = $state(untrack(() => b.from || (b.info.today ?? new Date().toISOString().slice(0, 10))));
	let first = $state(untrack(() => monthOf(focused)));
	let arrival = $state(''); // picked, and waiting for the departure
	let root = $state<HTMLElement>();

	const shown = $derived(Array.from({ length: months }, (_, i) => monthOf(`${first}-01`, i)));
	const format = (iso: string, options: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat(b.locale, { ...options, timeZone: 'UTC' }).format(new Date(`${iso}T00:00:00Z`));
	// Weeks start on Monday; 2024-01-01 was one.
	const weekdays = $derived(Array.from({ length: 7 }, (_, i) => format(addDays('2024-01-01', i), { weekday: 'short' })));
	const days = (month: string) => {
		const out: string[] = [];
		for (let d = `${month}-01`; d.startsWith(month); d = addDays(d, 1)) out.push(d);
		return out;
	};
	const column = (iso: string) => ((new Date(`${iso}T00:00:00Z`).getUTCDay() + 6) % 7) + 1;

	function pick(day: string) {
		focused = day;
		if (single) {
			b.from = b.to = day;
			onpick?.();
			return;
		}
		if (arrival && day > arrival) {
			b.to = day;
			arrival = '';
			onpick?.();
			return;
		}
		arrival = day;
		b.from = day;
		b.to = '';
	}

	function turn(by: number) {
		first = monthOf(`${first}-01`, by);
		focused = `${first}-01` < today ? today : `${first}-01`;
	}

	async function move(event: KeyboardEvent) {
		const forward = b.dir === 'rtl' ? -1 : 1;
		const step: Record<string, number> = { ArrowRight: forward, ArrowLeft: -forward, ArrowDown: 7, ArrowUp: -7 };
		if (!(event.key in step)) return;
		event.preventDefault();
		const next = addDays(focused, step[event.key]);
		focused = next < today ? today : next;
		if (!shown.includes(monthOf(focused))) first = monthOf(focused, focused > `${first}-01` ? 1 - months : 0);
		await tick();
		root?.querySelector<HTMLElement>(`[data-day="${focused}"]`)?.focus();
	}
</script>

<div class="calendar" data-part="calendar" bind:this={root}>
	<div class="months">
		{#each shown as month, i (month)}
			<div class="month" role="group" aria-label={format(`${month}-01`, { month: 'long', year: 'numeric' })}>
				<!-- The heading sits between the arrows, so it is centred over the grid and nothing overlaps it. -->
				<div class="head">
					{#if i === 0}<Button variant="quiet" icon={b.dir === 'rtl' ? 'right' : 'left'} iconOnly disabled={first <= monthOf(today)} onclick={() => turn(-1)}>{b.t('guest.month.previous')}</Button>{:else}<span class="slot"></span>{/if}
					<p class="name">{format(`${month}-01`, { month: 'long', year: 'numeric' })}</p>
					{#if i === shown.length - 1}<Button variant="quiet" icon={b.dir === 'rtl' ? 'left' : 'right'} iconOnly onclick={() => turn(1)}>{b.t('guest.month.next')}</Button>{:else}<span class="slot"></span>{/if}
				</div>
				<div class="grid" aria-hidden="true">{#each weekdays as w (w)}<span>{w}</span>{/each}</div>
				<!-- The days are buttons, so the grid only moves the focus among them. -->
				<!-- svelte-ignore a11y_no_static_element_interactions -->
				<div class="grid" onkeydown={move}>
					{#each days(month) as day, i (day)}
						<button
							type="button"
							data-day={day}
							data-in-range={b.from && b.to && day > b.from && day < b.to ? '' : undefined}
							style:grid-column-start={i === 0 ? column(day) : undefined}
							aria-label={format(day, { day: 'numeric', month: 'long', year: 'numeric' }) + (day < today ? `, ${b.t('guest.day.unavailable')}` : '')}
							aria-pressed={day === b.from || day === b.to}
							tabindex={day === focused ? 0 : -1}
							disabled={day < today}
							onclick={() => pick(day)}>{+day.slice(8)}</button>
					{/each}
				</div>
			</div>
		{/each}
	</div>
	{#if first <= monthOf(today)}<p class="legend">{b.t('guest.calendar.legend')}</p>{/if}
</div>

<style>
	.head {
		display: grid;
		grid-template-columns: var(--control-height) 1fr var(--control-height);
		align-items: center;
	}
	/* The arrows take the theme's text colour with no box of their own. */
	.head :global(.button.quiet),
	.head :global(.button.quiet:disabled) {
		background: transparent;
		border-color: transparent;
		color: var(--color-text);
	}
	.head :global(.button.quiet:disabled) {
		color: var(--color-disabled-text);
	}
	.legend {
		margin: var(--space-2) 0 0;
		font: var(--font-caption);
		color: var(--color-text-muted);
	}
	.months {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-6);
	}
	.month {
		flex: 1;
	}
	.name {
		margin: 0;
		text-align: center;
		white-space: nowrap; /* a month title is one line at one height, in every language */
		color: var(--color-text);
		font: var(--font-body-strong);
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
		text-align: center;
		font: var(--font-body);
		grid-auto-rows: var(--target-min);
		align-items: center;
	}
	.grid span {
		min-inline-size: 0;
		overflow: hidden;
		white-space: nowrap;
	}
	button {
		min-block-size: var(--target-min);
		min-inline-size: 0;
		padding: 0;
		border: 0;
		border-radius: var(--radius-control);
		background: transparent;
		color: var(--color-text);
		font: inherit;
		cursor: pointer;
	}
	button[data-in-range] {
		background: var(--color-action-wash);
	}
	button[aria-pressed='true'] {
		background: var(--color-action);
		color: var(--color-action-text);
	}
	button:disabled {
		color: var(--color-text-muted);
		opacity: 0.5;
		cursor: not-allowed;
	}
	button:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
	}
</style>
