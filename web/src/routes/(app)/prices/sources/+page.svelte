<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { daysBetween, formatDay } from '#lib/booking/dates.ts';
	import { t } from '#lib/i18n.ts';
	import type { Line } from '#lib/chart.ts';
	import { session } from '#lib/session.svelte.ts';
	import { changePts, defaultRange, focus, millions, pct, periodLabel, rangeFor, signed, stepFor, type CompareId, type PeriodId, type Report, type Source } from '#lib/sources.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LineChart from '#lib/ui/LineChart.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatTile from '#lib/ui/StatTile.svelte';

	const periods: PeriodId[] = ['day', 'week', 'month', 'quarter', 'year'];
	const compares: CompareId[] = ['off', 'previous', 'last_year'];

	// No period is picked at first: the range is the last three months, and the control shows no choice until one is made.
	let period = $state<PeriodId | ''>('');
	let compare = $state<CompareId>('off');
	let report = $state<Report | null>(null);
	let loaded = $state(false);
	let message = $state('');
	let open = $state<Source | null>(null);
	let all = $state(false);
	let search = $state('');
	let shown = $state(25);

	const range = $derived(period ? rangeFor(period, session.today) : defaultRange(session.today));
	const days = $derived(daysBetween(range.from, range.to) + 1);

	async function load() {
		try {
			const by = stepFor(range.from, range.to);
			report = await api.get<Report>(`/api/sources?from=${range.from}&to=${range.to}&by=${by}&compare=${compare}`);
			message = '';
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		void range.from, range.to, compare;
		load();
	});

	const labels = $derived((report?.periods ?? []).map(periodLabel));
	const last = $derived(report?.periods.length ?? 0);
	// Revenue of all sources in one period, for the note under the Revenue tile.
	const byPeriod = $derived((report?.periods ?? []).map((_, i) => (report?.sources ?? []).reduce((n, s) => n + s.series[i].revenue, 0)));
	const f = $derived(report ? focus(report) : null);
	const kept = $derived(report && report.total.revenue ? Math.round((report.total.keep / report.total.revenue) * 1000) / 10 : 0);
	const columns = $derived(report?.periods.slice(-3) ?? []);

	const lines = $derived<Line[]>(
		(report?.sources ?? []).map((s) => ({
			id: s.key,
			label: s.label,
			values: s.series.map((p) => Math.round(p.share / 100)),
			tone: s.label === 'Own website' ? 'brand' : s.label === 'Booking.com' ? 'main' : 'quiet'
		}))
	);

	const cell = (n: number) => `${n}%`;
	const rows = $derived.by(() => {
		if (!report) return [];
		const total = { key: 'total', label: t('sources.total'), revenue: report.total.revenue, share: 10000, nights: report.total.nights, keep: report.total.keep, keepPerNight: report.total.nights ? Math.floor(report.total.keep / report.total.nights) : 0, cancelRate: -1, kind: 'own' as const, series: [] };
		return [...report.sources, total] as Source[];
	});
	const isTotal = (s: Source) => s.key === 'total';
	const per = (s: Source, i: number) => (isTotal(s) ? '100%' : cell(Math.round((s.series[last - columns.length + i]?.share ?? 0) / 100)));
	const change = (s: Source) => {
		if (isTotal(s)) return '';
		const n = changePts(s);
		return `${signed(n)} ${t('sources.pts')}`;
	};
	const delta = (s: Source) => (s.compare ? `${millions(s.compare.revenue)}` : '');

	const tableColumns = $derived([
		{ id: 'source', label: t('sources.col.source'), value: (s: Source) => s.label, priority: 'main' as const },
		{ id: 'revenue', label: t('sources.col.revenue'), value: (s: Source) => millions(s.revenue), priority: 'status' as const, align: 'end' as const },
		{ id: 'share', label: t('sources.col.share'), value: (s: Source) => pct(s.share), priority: 'detail' as const, align: 'end' as const },
		...columns.map((p, i) => ({ id: `p${i}`, label: periodLabel(p), value: (s: Source) => per(s, i), priority: 'extra' as const, align: 'end' as const })),
		{ id: 'change', label: t('sources.col.change'), value: change, priority: 'extra' as const, align: 'end' as const },
		...(compare === 'off' ? [] : [{ id: 'before', label: t('sources.col.before'), value: delta, priority: 'extra' as const, align: 'end' as const }]),
		{ id: 'nights', label: t('sources.col.nights'), value: (s: Source) => String(s.nights), priority: 'extra' as const, align: 'end' as const },
		{ id: 'keep', label: t('sources.col.keep'), value: (s: Source) => millions(s.keepPerNight), priority: 'detail' as const, align: 'end' as const },
		{ id: 'cancel', label: t('sources.col.cancel'), value: (s: Source) => (s.cancelRate < 0 ? '' : pct(s.cancelRate)), priority: 'extra' as const, align: 'end' as const },
		{ id: 'actions', label: t('sources.col.details'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	]);

	const campaigns = $derived((report?.campaigns ?? []).filter((c) => c.label.toLowerCase().includes(search.trim().toLowerCase())));
	const visible = $derived(all ? campaigns.slice(0, shown) : campaigns.slice(0, 10));
</script>

<svelte:head><title>{t('sources.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('sources.title')} note={t('sources.note')} />

<Section title={t('sources.periodTitle')}>
	<div class="controls">
		<div role="group" aria-label={t('sources.period')} class="control"><span class="label" aria-hidden="true">{t('sources.period')}</span>
			<Segmented options={periods.map((p) => ({ id: p, label: t(`sources.p.${p}`) }))} value={period} onchange={(id) => (period = id as PeriodId)} />
		</div>
		<div role="group" aria-label={t('sources.compare')} class="control"><span class="label" aria-hidden="true">{t('sources.compare')}</span>
			<Segmented options={compares.map((c) => ({ id: c, label: t(`sources.c.${c}`) }))} value={compare} onchange={(id) => (compare = id as CompareId)} />
		</div>
	</div>
	<p class="hint">
		{t('sources.range', { from: formatDay(range.from), to: formatDay(range.to), days })}
		{#if compare === 'off'}{t('sources.noCompare')}{:else if report?.compare}{t('sources.comparing', { from: formatDay(report.compare.from), to: formatDay(report.compare.to) })}{/if}
	</p>
</Section>

<LoadState {loaded} {message} what={t('sources.title')} onretry={load} />

{#if loaded && report}
	{#if report.sources.length === 0}
		<EmptyState title={t('sources.emptyTitle')} text={t('sources.empty')} />
	{:else}
		{#if f}
			<p class="strip" role="status">
				{t('sources.focus', { best: f.best.label, bestKeep: millions(f.best.keepPerNight), pts: signed(f.ownPts), site: f.vsSite.label, gap: millions(Math.abs(f.gap)), more: f.gap >= 0 ? t('sources.more') : t('sources.less') })}
				<Button variant="quiet" href="/prices/sales">{t('sources.seeChannels')}</Button>
			</p>
		{/if}

		<div class="tiles">
			<StatTile label={t('sources.revenue')} value={millions(report.total.revenue)} note={report.periods.map((p, i) => `${periodLabel(p)} ${millions(byPeriod[i])}`).join(', ')} />
			<StatTile label={t('sources.youKeep')} value={millions(report.total.keep)} note={t('sources.keptNote', { pct: kept, cost: millions(report.total.revenue - report.total.keep) })} />
			<StatTile label={t('sources.own')} value={pct(report.groups.own)} note={t('sources.groupNote', { sites: pct(report.groups.bookingSites), sellers: pct(report.groups.sellers) })} />
		</div>

		<Section title={t('sources.tableTitle', { n: report.sources.length })} note={t('sources.tableNote')}>
			<DataTable labelled label={t('sources.tableTitle', { n: report.sources.length })} rows={rows} columns={tableColumns} rowKey={(s) => s.key} marked="total" onopen={(s) => !isTotal(s) && (open = s)}>
				{#snippet cell(s, column)}
					{#if column.id === 'actions'}
						{#if !isTotal(s)}<Button variant="quiet" onclick={() => (open = s)}>{t('sources.details')}<span class="visually-hidden"> {s.label}</span></Button>{/if}
					{:else}
						{column.value(s)}
					{/if}
				{/snippet}
			</DataTable>
		</Section>

		<Section title={t('sources.chartTitle')} note={t('sources.chartNote')}>
			{#if report.sources.length < 2 || report.periods.length < 2}
				<p class="hint">{t('sources.needTwo')}</p>
			{:else}
				<LineChart label={t('sources.chartTitle')} {lines} xLabels={labels} format={(v) => `${v}%`} />
			{/if}
		</Section>

		{#if report.campaigns.length}
			<Section title={t('sources.campaignTitle', { n: report.campaigns.length })} note={t('sources.campaignNote')}>
				{#if all}
					<Field label={t('sources.search')} type="search" bind:value={search} />
				{/if}
				<DataTable labelled
					label={t('sources.campaignTitle', { n: report.campaigns.length })}
					rows={visible}
					columns={[
						{ id: 'label', label: t('sources.col.link'), value: (c) => c.label, priority: 'main' },
						{ id: 'revenue', label: t('sources.col.revenue'), value: (c) => millions(c.revenue), priority: 'status', align: 'end' },
						{ id: 'bookings', label: t('sources.col.bookings'), value: (c) => String(c.bookings), priority: 'detail', align: 'end' },
						{ id: 'nights', label: t('sources.col.nights'), value: (c) => String(c.nights), priority: 'extra', align: 'end' }
					]}
					rowKey={(c) => c.label}
				/>
				{#if !all && campaigns.length > 10}
					<Button variant="secondary" onclick={() => (all = true)}>{t('sources.showAll', { n: campaigns.length })}</Button>
				{:else if all && shown < campaigns.length}
					<Button variant="secondary" onclick={() => (shown += 25)}>{t('sources.more25')}</Button>
				{/if}
			</Section>
		{/if}
	{/if}
{/if}

<SidePanel title={open?.label ?? ''} open={open !== null} onclose={() => (open = null)}>
	{#if open}
		<dl class="facts">
			<dt>{t('sources.col.revenue')}</dt><dd>{millions(open.revenue)}</dd>
			<dt>{t('sources.col.nights')}</dt><dd>{open.nights}</dd>
			<dt>{t('sources.avg')}</dt><dd>{open.nights ? millions(Math.floor(open.revenue / open.nights)) : '-'}</dd>
			<dt>{t('sources.col.keep')}</dt><dd>{millions(open.keepPerNight)}</dd>
			<dt>{t('sources.col.cancel')}</dt><dd>{pct(open.cancelRate)}</dd>
		</dl>
	{/if}
	{#snippet actions()}
		<Button href="/prices/sales">{t('sources.seeSales')}</Button>
	{/snippet}
</SidePanel>

<style>
	.control { display: flex; flex-direction: column; gap: var(--gap-tight); }
	.label { font: var(--font-label); color: var(--color-text-subtle); }
	.controls {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-4);
	}
	.hint {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.strip {
		margin: 0;
		padding: var(--space-2) var(--space-3);
		border-radius: var(--radius-control);
		background: var(--color-status-info-bg);
		color: var(--color-status-info-fg);
		font: var(--font-body);
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: var(--gap-tight);
	}
	.facts {
		display: grid;
		grid-template-columns: 1fr auto;
		gap: var(--gap-tight);
		margin: 0;
	}
	.facts dd {
		margin: 0;
		text-align: end;
		font-variant-numeric: tabular-nums;
	}
	@media (width < 640px) {
		.tiles {
			grid-template-columns: 1fr;
		}
	}
</style>
