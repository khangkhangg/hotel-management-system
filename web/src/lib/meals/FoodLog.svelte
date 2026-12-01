<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { when } from '#lib/meals/approvals.ts';
	import FoodReport from '#lib/meals/FoodReport.svelte';
	import History from '#lib/meals/History.svelte';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import QuickRanges from '#lib/ui/QuickRanges.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Booked = { date: string; slot: string; dish: string; portions: number };
	type Purchase = { paidOn: string; buyer: string; total: number; lines: number; reason: string };
	type Request = {
		kind: 'purchase' | 'large_order' | 'dish_cost' | 'margin';
		status: 'pending' | 'approved' | 'rejected' | 'lapsed' | 'withdrawn';
		approver: string; standIn: string; askedBy: string; askedAt: string; decideBy: string; decidedBy: string; reason: string;
		figures: { name?: string; total?: number; sales?: number; cost?: number; price?: number; before?: number; after?: number };
	};
	type Log = { currency: string; meals: number; closed: number; counted: number; asBooked: number; booked: Booked[]; purchases: Purchase[]; approvals: Request[] };

	let view = $state('summary');
	let from = $state(addDays(session.today, -6));
	let to = $state(addDays(session.today, 7));
	let log = $state<Log | null>(null);
	let message = $state('');
	let failed = $state('');
	let asked = 0;

	async function load() {
		const turn = ++asked;
		message = '';
		log = null;
		try {
			const got = await api.get<Log>(`/api/meals/reports?from=${from}&to=${to}`);
			if (turn === asked) log = got;
		} catch (e) {
			if (turn === asked) message = errorText(e);
		}
	}
	$effect(() => {
		if (from && to) void load();
	});

	async function save() {
		failed = '';
		try {
			const csv = await api.get<string>(`/api/meals/reports.csv?from=${from}&to=${to}&view=${view}`);
			const link = document.createElement('a');
			link.href = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
			link.download = `food-${view}-${from}-to-${to}.csv`;
			link.click();
			URL.revokeObjectURL(link.href);
		} catch (e) {
			failed = errorText(e);
		}
	}

	const money = (n: number) => formatMoney(n, log?.currency ?? session.currency);
	const what = (r: Request) => t(`meals.reports.kind.${r.kind}`, { name: r.figures.name ?? '' });
	function figures(r: Request) {
		const f = r.figures;
		if (r.kind === 'purchase') return t('meals.reports.listTotal', { total: money(f.total ?? 0) });
		if (r.kind === 'dish_cost') return t('meals.reports.costMove', { before: money(f.before ?? 0), after: money(f.after ?? 0) });
		const value = (r.kind === 'margin' ? f.price : f.sales) ?? 0;
		const head = t(`meals.reports.value.${r.kind}`, { value: money(value) });
		return f.cost == null ? head : `${head}, ${t('meals.reports.margin', { cost: money(f.cost), margin: money(value - f.cost) })}`;
	}
	function answer(r: Request) {
		if (r.status === 'pending') return t('meals.reports.waitsFor', { name: r.standIn || t(`meals.reports.role.${r.approver}`), when: when(r.decideBy) });
		return [r.decidedBy, r.reason].filter(Boolean).join(': ');
	}
	const tones = { pending: 'warning', approved: 'success', rejected: 'danger', lapsed: 'neutral', withdrawn: 'neutral' } as const;

	const bookedColumns = [
		{ id: 'dish', label: t('meals.reports.dish'), value: (b: Booked) => b.dish, priority: 'main' as const },
		{ id: 'meal', label: t('meals.reports.meal'), value: (b: Booked) => `${t(`meals.slot.${b.slot}`)}, ${formatDay(b.date)}` },
		{ id: 'portions', label: t('meals.reports.portions'), value: (b: Booked) => String(b.portions), priority: 'status' as const, align: 'end' as const }
	];
	const requestColumns = [
		{ id: 'what', label: t('meals.reports.request'), value: what, priority: 'main' as const },
		{ id: 'figures', label: t('meals.reports.figures'), value: figures },
		{ id: 'asked', label: t('meals.reports.asked'), value: (r: Request) => `${r.askedBy}, ${when(r.askedAt)}` },
		{ id: 'status', label: t('meals.reports.status'), value: (r: Request) => t(`meals.reports.status.${r.status}`), priority: 'status' as const },
		{ id: 'answer', label: t('meals.reports.answer'), value: answer }
	];
	const purchaseColumns = [
		{ id: 'paid', label: t('meals.reports.paidOn'), value: (p: Purchase) => formatDay(p.paidOn), priority: 'main' as const },
		{ id: 'buyer', label: t('meals.reports.buyer'), value: (p: Purchase) => p.buyer },
		{ id: 'lines', label: t('meals.reports.lines'), value: (p: Purchase) => String(p.lines), align: 'end' as const },
		{ id: 'reason', label: t('meals.reports.reason'), value: (p: Purchase) => p.reason },
		{ id: 'total', label: t('meals.reports.paid'), value: (p: Purchase) => money(p.total), priority: 'status' as const, align: 'end' as const }
	];
</script>

<div class="food">
	<div class="bar">
		<Segmented options={[{ id: 'summary', label: t('meals.reports.summary') }, { id: 'meals', label: t('meals.reports.meals') }, { id: 'spending', label: t('meals.reports.spending') }]} bind:value={view} />
		{#if view !== 'summary'}<Button variant="secondary" onclick={save}>{t('meals.reports.export')}</Button>{/if}
	</div>
	{#if view === 'summary'}
	<FoodReport />
	{:else}
	{#if failed}<p class="notice danger" role="alert">{failed}</p>{/if}
	<div><QuickRanges onpick={(f, u) => ((from = f), (to = u))} /></div>
	<FormGrid>
		<Field label={t('meals.times.from')} type="date" bind:value={from} />
		<Field label={t('meals.times.to')} type="date" bind:value={to} />
	</FormGrid>

	<LoadState loaded={!!log} {message} what={t('meals.reports.what')} onretry={load} />
	{#if log && view === 'meals'}
		<Section title={t('meals.history.title')} note={t('meals.reports.closed', { closed: log.closed, meals: log.meals, counted: log.counted, estimate: log.asBooked })}>
			<History range={{ from, to }} />
		</Section>
		<Section title={t('meals.reports.booked')}>
			<DataTable flush label={t('meals.reports.booked')} rows={log.booked} columns={bookedColumns} rowKey={(b) => b.date + b.slot + b.dish}>
				{#snippet empty()}<p>{t('meals.reports.noBooked')}</p>{/snippet}
			</DataTable>
		</Section>
	{:else if log}
		<Section title={t('meals.reports.requests')}>
			<DataTable flush label={t('meals.reports.requests')} rows={log.approvals} columns={requestColumns} rowKey={(r) => r.kind + r.askedAt + (r.figures.name ?? '')}>
				{#snippet cell(r, column)}{#if column.id === 'status'}<StatusBadge tone={tones[r.status]}>{column.value(r)}</StatusBadge>{:else}{column.value(r)}{/if}{/snippet}
				{#snippet empty()}<p>{t('meals.reports.noRequests')}</p>{/snippet}
			</DataTable>
		</Section>
		<Section title={t('meals.reports.purchases')} note={t('meals.reports.spent', { total: money(log.purchases.reduce((n, p) => n + p.total, 0)), n: log.purchases.length })}>
			<DataTable flush label={t('meals.reports.purchases')} rows={log.purchases} columns={purchaseColumns} rowKey={(p) => p.paidOn + p.buyer + p.total + p.reason}>
				{#snippet empty()}<p>{t('meals.reports.noPurchases')}</p>{/snippet}
			</DataTable>
		</Section>
	{/if}
	{/if}
</div>

<style>
	.food {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
	.bar {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--gap-related);
	}
	p {
		margin: 0;
	}
</style>
