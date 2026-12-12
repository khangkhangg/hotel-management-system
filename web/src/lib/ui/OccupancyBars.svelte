<script lang="ts">
	import { dateFormat } from '#lib/format.ts';
	import { formatDay, weekday } from '#lib/booking/dates.ts';
	import type { Night } from '#lib/booking/occupancy.ts';
	import { t } from '#lib/i18n.ts';

	// One bar per night, as tall as the share of rooms held. Friday and Saturday are marked, because that is where a gap costs most.
	let { nights, label }: { nights: Night[]; label: string } = $props();
	// The day comes from the date itself: the names are in the staff language.
	const weekend = (date: string) => [5, 6].includes(new Date(date).getUTCDay());
	const initial = (date: string) => dateFormat({ weekday: 'narrow', timeZone: 'UTC' }).format(new Date(date));
</script>

<div class="plot">
	<p class="scale" data-part="scale" aria-hidden="true"><span>100%</span><span>0</span></p>
<ul class="bars" aria-label={label}>
	{#each nights as n (n.date)}
		<li title={`${weekday(n.date)} ${formatDay(n.date)}: ${t(n.booked > n.total ? 'today.nightOver' : 'today.nightCount', { booked: n.booked, total: n.total })}`} aria-label={`${weekday(n.date)} ${formatDay(n.date)}: ${t(n.booked > n.total ? 'today.nightOver' : 'today.nightCount', { booked: n.booked, total: n.total })}`} data-weekend={weekend(n.date) ? 'true' : undefined} data-over={n.booked > n.total ? 'true' : undefined}>
			<span class="track" aria-hidden="true"><span class="bar" style="--pct: {n.percent}"></span></span>
			<span class="day" aria-hidden="true">{initial(n.date)}</span>
			<span class="num" aria-hidden="true">{n.date.slice(8)}</span>
		</li>
	{/each}
</ul>
</div>

<style>
	.plot { display: grid; grid-template-columns: auto minmax(0, 1fr); column-gap: var(--space-2); }
	.scale { margin: 0; display: flex; flex-direction: column; justify-content: space-between; block-size: var(--field-min); font: var(--font-caption); color: var(--color-text-muted); }
	.bars {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-auto-flow: column;
		grid-auto-columns: minmax(0, 1fr);
		gap: var(--gap-tight);
	}
	li {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--gap-tight);
		font: var(--font-caption);
		color: var(--color-text-muted);
	}
	li[data-weekend='true'] {
		color: var(--color-text);
		font-weight: var(--font-weight-semibold);
	}
	.track {
		display: flex;
		align-items: flex-end;
		inline-size: 100%;
		block-size: var(--field-min);
		border-radius: var(--radius-md);
		background: var(--color-surface-muted);
		overflow: hidden;
	}
	li[data-over='true'] .bar { background: var(--color-status-danger-dot); }
	.bar {
		display: block;
		inline-size: 100%;
		block-size: calc(var(--pct) * 1%);
		min-block-size: var(--space-1);
		background: var(--color-action);
	}
</style>
