<script lang="ts">
	import { formatDay, weekday } from '#lib/booking/dates.ts';
	import type { Night } from '#lib/booking/occupancy.ts';
	import { t } from '#lib/i18n.ts';
	import Section from '#lib/ui/Section.svelte';

	// The next nights as bars, so gaps are visible. The count is written under each bar, so the bar is never the only way to read it.
	let { nights, title, lastYear }: { nights: Night[]; title: string; lastYear?: Night[] } = $props();
	// The same number under every night says nothing, so the line is left out.
	const showLast = $derived(!!lastYear && new Set(lastYear.map((n) => n.booked)).size > 1);
</script>

<Section {title} note={t('occupancy.definition')}>
	<div class="plot">
	<p class="scale" data-part="scale" aria-hidden="true"><span>100%</span><span>0</span></p>
<ol class="bars" aria-label={title}>
		{#each nights as n, i (n.date)}
			<li title={`${weekday(n.date)} ${formatDay(n.date)}: ${t(n.booked > n.total ? 'today.nightOver' : 'today.nightCount', { booked: n.booked, total: n.total })}`}>
				<span class="bar" aria-hidden="true"><span class="fill" class:over={n.booked > n.total} style:block-size="{n.percent}%"></span></span>
				<span class="count full">{t(n.booked > n.total ? 'today.nightOver' : 'today.nightCount', { booked: n.booked, total: n.total })}</span><span class="count short" aria-hidden="true" class:over={n.booked > n.total}>{n.booked}/{n.total}</span>
				<span class="day"><span>{weekday(n.date)}</span> <span>{Number(n.date.slice(8))}</span></span>
				{#if showLast && lastYear?.[i]?.total}<span class="day lastyear">{t('today.lastYear', { n: lastYear[i].booked })}</span>{/if}
			</li>
		{/each}
	</ol>
</div>
</Section>

<style>
	.plot { display: grid; grid-template-columns: auto minmax(0, 1fr); column-gap: var(--space-2); }
	.scale { margin: 0; display: flex; flex-direction: column; justify-content: space-between; block-size: var(--control-height-tall); font: var(--font-caption); color: var(--color-text-muted); }
	.bars { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(14, minmax(0, 1fr)); gap: var(--space-1); }
	li { display: flex; flex-direction: column; align-items: center; gap: var(--space-1); min-inline-size: 0; }
	.bar { display: flex; align-items: flex-end; inline-size: 100%; block-size: var(--control-height-tall); background: var(--color-surface-sunken); border-radius: var(--radius-control); overflow: hidden; }
	.fill { inline-size: 100%; background: var(--color-action); }
	.fill.over { background: var(--color-status-danger-dot); }
	.short { display: none; }
	@media (width < 1024px) { .short { display: block; } .full { position: absolute; inline-size: var(--border-width); block-size: var(--border-width); overflow: hidden; clip-path: inset(50%); } .short.over { color: var(--color-status-danger-fg); font-weight: 600; } }
	.day { white-space: nowrap; } /* "Wed 16" stays on one line, so a night is a bar, a count and a day */
	.day > span { white-space: nowrap; }
	.lastyear { white-space: normal; text-wrap: balance; }
	@media (width < 1024px) { .lastyear { display: none; } .scale { display: none; } .plot { grid-template-columns: minmax(0, 1fr); } }
	.count, .day { font: var(--font-caption); color: var(--color-text-muted); text-align: center; hyphens: auto; /* a long word in another language breaks at a syllable, not anywhere */ }
	@media (width < 640px) {
		.day:not(.lastyear) { white-space: normal; } /* "Thứ 2 14" is wider than a phone column, so the date may wrap; "Wed 16" stays on one line */
		.lastyear { position: absolute; inline-size: var(--border-width); block-size: var(--border-width); overflow: hidden; clip-path: inset(50%); }
		.bars { grid-template-columns: repeat(7, minmax(0, 1fr)); row-gap: var(--space-3); }
	}
</style>
