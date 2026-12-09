<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';
	import type { Booking } from '../../booking.svelte.ts';

	// 2 large day numbers joined by a line with 1 mark per night.
	let { b, onopen }: { b: Booking; onopen?: () => void } = $props();
	const part = (iso: string, options: Intl.DateTimeFormatOptions) =>
		iso ? new Intl.DateTimeFormat(b.locale, { ...options, timeZone: 'UTC' }).format(new Date(`${iso}T00:00:00Z`)) : '';
	const nights = $derived(Math.max(0, b.nights));
</script>

{#snippet end(key: string, iso: string)}
	<span class="label">{b.t(key)}</span>
	<span class="figure">{part(iso, { day: 'numeric' }) || '–'}</span>
	<span class="long">{part(iso, { weekday: 'long' })}{iso ? ', ' : ''}{part(iso, { month: 'long' })}</span>
	<span class="short">{part(iso, { weekday: 'short', day: 'numeric', month: 'short', year: 'numeric' })}</span>
{/snippet}

<div class="nights">
	{#if onopen}
		<button type="button" class="end" data-part="date-open" onclick={onopen}>{@render end('guest.arrive', b.from)}</button>
	{:else}
		<p class="end">{@render end('guest.arrive', b.from)}</p>
	{/if}
	<div class="joint">
		<p><Icon name="moon" />{nights > 0 ? b.t('guest.nights', { count: nights }) : b.t('guest.chooseDates')}</p>
		<span class="timeline" data-part="timeline" aria-hidden="true">
			{#each { length: nights }, i (i)}<span data-night></span>{/each}
		</span>
	</div>
	{#if onopen}
		<button type="button" class="end last" data-part="date-open" onclick={onopen}>{@render end('guest.leave', b.to)}</button>
	{:else}
		<p class="end last">{@render end('guest.leave', b.to)}</p>
	{/if}
</div>

<style>
	.nights {
		display: flex;
		align-items: center;
		gap: 16px;
		min-inline-size: 0;
	}
	.end {
		font: var(--font-body);
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		margin: 0;
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--color-text);
		text-align: start;
	}
	button {
		min-inline-size: var(--control-height);
		cursor: pointer;
	}
	.last {
		align-items: flex-end;
		text-align: end;
	}
	.label {
		color: var(--color-text-muted);
		font: var(--font-label);
	}
	.figure {
		font: 800 64px / 1 var(--tech-digits);
		font-variant-numeric: tabular-nums;
	}
	.long {
		display: none;
	}
	.joint {
		flex: 1;
		min-inline-size: 0;
		text-align: center;
	}
	.joint p {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		margin: 0 0 8px;
		color: var(--color-action-ink);
		font: 500 14px / 20px var(--tech-sans);
	}
	.timeline {
		display: flex;
		align-items: center;
		block-size: 12px;
	}
	[data-night] {
		position: relative;
		flex: 1;
		block-size: 2px;
		background: var(--color-action);
	}
	[data-night]::before,
	[data-night]:last-child::after {
		content: '';
		position: absolute;
		inset-block-start: -4px;
		inset-inline-start: 0;
		inline-size: 10px;
		block-size: 10px;
		border-radius: 50%;
		background: var(--color-action);
	}
	[data-night]:last-child::after {
		inset-inline: auto 0;
	}
	/* On a phone the count takes its own line, so it never wraps a letter at a time between the two dates. */
	@media (max-width: 479px) {
		.nights {
			flex-wrap: wrap;
		}
		.joint {
			order: 3;
			flex: 1 1 100%;
		}
	}
	@media (min-width: 640px) {
		.figure {
			font-size: 80px;
		}
		.long {
			display: block;
		}
		.short {
			display: none;
		}
	}
</style>
