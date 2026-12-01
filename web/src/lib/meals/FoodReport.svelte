<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { addDays } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Section from '#lib/ui/Section.svelte';
	import StatTile from '#lib/ui/StatTile.svelte';

	type Line = { name: string; offer: boolean; sold: number; sales: number; cost: number | null; margin: number | null; marginPct: number | null };
	type Report = {
		currency: string; meals: number; closed: number; counted: number; asBooked: number; lines: Line[];
		sales: number; soldCost: number | null; margin: number | null; marginPct: number | null;
		included: { portions: number; cost: number | null }; cost: number | null; spend: number; purchases: number;
		budget: number | null; budgetPeriod: 'week' | 'month';
		previous: { sales: number; margin: number | null; spend: number } | null;
	};

	// the report covers up to yesterday, so on the 1st it opens at the month that just ended
	let month = $state(addDays(session.today, -1).slice(0, 7));
	let report = $state<Report | null>(null);
	let message = $state('');
	let asked = 0;

	async function load() {
		const turn = ++asked;
		message = '';
		report = null;
		try {
			const got = await api.get<Report>(`/api/meals/food-report?month=${month}`);
			if (turn === asked) report = got;
		} catch (e) {
			if (turn === asked) message = errorText(e);
		}
	}
	$effect(() => {
		if (month) void load();
	});

	const money = (n: number) => formatMoney(n, report?.currency ?? session.currency);
	const known = (n: number | null, unknown = t('meals.food.unknown')) => (n === null ? unknown : money(n));
	const empty = $derived(!!report && !report.lines.length && !report.included.portions && !report.spend && !report.closed);

	function budgetNote(r: Report) {
		if (!r.budget) return t('meals.food.noBudget');
		if (r.budgetPeriod === 'week') return t('meals.food.weekBudget', { budget: money(r.budget) });
		const values = { pct: Math.round((r.spend * 100) / r.budget), budget: money(r.budget), amount: money(Math.abs(r.budget - r.spend)) };
		return t(r.spend > r.budget ? 'meals.food.over' : 'meals.food.left', values);
	}
	function marginNote(r: Report) {
		const share = r.marginPct === null ? t('meals.food.sales', { sales: money(r.sales) }) : t('meals.food.ofSales', { pct: r.marginPct, sales: money(r.sales) });
		const p = r.previous;
		const unknown = t('meals.food.unknownInline');
		return `${share} ${p ? t('meals.food.last', { sales: money(p.sales), margin: known(p.margin, unknown), spend: money(p.spend) }) : t('meals.food.first')}`;
	}

	const columns = [
		{ id: 'name', label: t('meals.food.name'), value: (l: Line) => (l.offer ? t('meals.food.supplement', { name: l.name }) : l.name), priority: 'main' as const },
		{ id: 'sold', label: t('meals.food.sold'), value: (l: Line) => String(l.sold), align: 'end' as const },
		{ id: 'sales', label: t('meals.food.salesColumn'), value: (l: Line) => money(l.sales), align: 'end' as const },
		{ id: 'cost', label: t('meals.food.cost'), value: (l: Line) => known(l.cost), align: 'end' as const },
		{ id: 'margin', label: t('meals.food.marginColumn'), value: (l: Line) => (l.marginPct === null ? known(l.margin) : `${known(l.margin)}, ${l.marginPct}%`), align: 'end' as const }
	];
</script>

<Field type="month" label={t('meals.food.month')} bind:value={month} />
<LoadState loaded={!!report} {message} what={t('meals.food.what')} onretry={load} />
{#if report && empty}
	<EmptyState title={t('meals.food.emptyTitle')} text={t('meals.food.emptyText')} />
{:else if report}
	<div class="tiles">
		<StatTile label={t('meals.food.spend')} value={money(report.spend)} note={budgetNote(report)} />
		<StatTile
			label={t('meals.food.closed')}
			value={t('meals.food.closedOf', { closed: report.closed, meals: report.meals })}
			note={t('meals.food.closedNote', { counted: report.counted, estimate: report.asBooked, open: report.meals - report.closed })}
		/>
		<StatTile label={t('meals.food.margin')} value={known(report.margin)} note={marginNote(report)} />
	</div>
	{#if report.cost === null}<p>{t('meals.food.missing')}</p>{/if}
	<Section title={t('meals.food.table')}>
		<DataTable flush label={t('meals.food.table')} rows={report.lines} {columns} rowKey={(l) => `${l.offer} ${l.name}`}>
			<!-- a phone hides the column headings, so each figure names itself there -->
			{#snippet cell(line, column)}{#if column.id !== 'name'}<span class="phone" aria-hidden="true">{column.label}:{' '}</span>{/if}{column.value(line)}{/snippet}
			{#snippet empty()}<p>{t('meals.food.noSales')}</p>{/snippet}
		</DataTable>
		<p>{t('meals.food.total', { sales: money(report.sales), cost: known(report.soldCost, t('meals.food.unknownInline')), margin: known(report.margin, t('meals.food.unknownInline')) })}</p>
		<p>{t('meals.food.included', { portions: report.included.portions, cost: known(report.included.cost, t('meals.food.unknownInline')) })}</p>
		<p>{t('meals.food.gap', { spend: money(report.spend), cost: known(report.cost, t('meals.food.unknownInline')) })}</p>
	</Section>
{/if}

<style>
	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--field-min), 1fr));
		gap: var(--gap-group);
	}
	p {
		margin: 0;
	}
	.phone {
		display: none;
	}
	@media (width < 640px) {
		.phone {
			display: inline;
		}
	}
</style>
