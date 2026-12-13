<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { fullMoney } from '#lib/booking/money.ts';
	import { payoutsCsv } from '#lib/booking/payoutsCsv.ts';
	import { t } from '#lib/i18n.ts';
	import QuickRanges from '#lib/ui/QuickRanges.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import { payoutReport } from '#lib/booking/payoutReport.ts';
	import { session } from '#lib/session.svelte.ts';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Row = { date: string; provider: string; currency: string; payments: number; gross: number; refunds: number; net: number; imported?: boolean; fees: number; stillToCome: number; late: number };
	type Bill = { provider: string; currency: string; reference: string; amount: number; dueOn: string; paidOn: string | null; late: boolean };

	const iso = (d: Date) => d.toISOString().slice(0, 10);
	const daysBack = (n: number) => iso(new Date(Date.parse(session.today) - n * 86400000));
	let from = $state(daysBack(29));
	let to = $state(session.today);
	let rows = $state<Row[]>([]);
	let bills = $state<Bill[]>([]);
	let loaded = $state(false);
	let message = $state('');

	async function load() {
		message = '';
		shown = 25;
		try {
			[rows, bills] = await Promise.all([api.get<Row[]>(`/api/payouts?from=${from}&to=${to}`), api.get<Bill[]>(`/api/payouts/bills?from=${from}&to=${to}`)]);
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	$effect(() => {
		from;
		to;
		load();
	});

	const total = $derived(rows.reduce((n, r) => n + r.net, 0));
	const taken = $derived(rows.reduce((n, r) => n + r.gross, 0));
	const refunded = $derived(rows.reduce((n, r) => n + r.refunds, 0));
	const late = $derived(rows.reduce((n, r) => n + (r.late ?? 0), 0));
	const noReport = $derived(rows.filter((r) => !r.imported).length);
	// A day with no imported report has no fee or bank figure to show, so the cell stays a dash rather than a made-up zero.
	const settle = (r: Row, n: number) => (r.imported ? fullMoney(n, r.currency) : '—');
	function exportCsv() {
		const head = ['date', 'provider', 'currency', 'gross', 'refunds', 'net', 'fees', 'stillToCome', 'late'].map((k) => t(`payouts.csv.${k}`));
		const url = URL.createObjectURL(new Blob([payoutsCsv(rows, head)], { type: 'text/csv' }));
		const a = document.createElement('a');
		a.href = url;
		a.download = `payouts-${from}-to-${to}.csv`;
		a.click();
		URL.revokeObjectURL(url);
	}
	const canImport = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager');
	let importing = $state(false);
	let provider = $state('');
	let report = $state<ReturnType<typeof payoutReport> | null>(null);
	let importError = $state('');
	async function pickReport(event: Event) {
		const file = (event.target as HTMLInputElement).files?.[0];
		importError = '';
		report = file ? payoutReport(await file.text(), session.currency) : null;
	}
	async function importReport(event: SubmitEvent) {
		event.preventDefault();
		if (!report?.lines || !provider.trim()) return;
		try {
			await api.post('/api/payouts/import', { provider: provider.trim(), currency: session.currency, lines: report.lines });
			importing = false;
			report = null;
			toasts.show(t('payouts.imported'));
			await load();
		} catch (e) {
			importError = errorText(e);
		}
	}
	// The list pages at 25 rows; the totals always cover every row.
	let shown = $state(25);
	const columns = [
		{ id: 'date', label: t('payouts.date'), value: (r: Row) => formatDay(r.date), priority: 'main' as const },
		{ id: 'provider', label: t('payouts.provider'), value: (r: Row) => `${r.provider} · ${r.payments === 1 ? t('payments.countOne') : t('payments.count', { n: r.payments })}`, priority: 'detail' as const },
		{ id: 'gross', label: t('payouts.gross'), value: (r: Row) => fullMoney(r.gross, r.currency), priority: 'extra' as const, align: 'end' as const },
		{ id: 'refunds', label: t('payouts.refunds'), value: (r: Row) => fullMoney(r.refunds, r.currency), priority: 'extra' as const, align: 'end' as const },
		{ id: 'net', label: t('payouts.net'), value: (r: Row) => fullMoney(r.net, r.currency), priority: 'status' as const, align: 'end' as const },
		{ id: 'fees', label: t('payouts.fees'), value: (r: Row) => settle(r, r.fees), priority: 'extra' as const, align: 'end' as const },
		{ id: 'still', label: t('payouts.still'), value: (r: Row) => settle(r, r.stillToCome), priority: 'extra' as const, align: 'end' as const },
		{ id: 'late', label: t('payouts.late'), value: (r: Row) => settle(r, r.late), priority: 'extra' as const, align: 'end' as const }
	];
	const billColumns = [
		{ id: 'provider', label: t('payouts.channel'), value: (b: Bill) => b.provider, priority: 'main' as const },
		{ id: 'ref', label: t('payouts.reference'), value: (b: Bill) => b.reference, priority: 'detail' as const },
		{ id: 'due', label: t('payouts.dueOn'), value: (b: Bill) => formatDay(b.dueOn), priority: 'extra' as const },
		{ id: 'amount', label: t('payouts.amount'), value: (b: Bill) => fullMoney(b.amount, b.currency), priority: 'detail' as const, align: 'end' as const },
		{ id: 'state', label: t('payouts.state'), value: (b: Bill) => (b.paidOn ? t('payouts.paidOn', { date: b.paidOn }) : b.late ? t('payouts.late') : t('payouts.notDue')), priority: 'status' as const, align: 'end' as const }
	];
	const currency = $derived(rows[0]?.currency ?? session.currency);
</script>

<svelte:head><title>{t('payouts.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('payouts.title')} note={t('payouts.note')}>
	{#snippet secondary()}
		{#if canImport}<Button variant="secondary" onclick={() => ((importing = true), (report = null), (importError = ''))}>{t('payouts.import')}</Button>{/if}
		{#if rows.length}<Button variant="secondary" icon="file" onclick={exportCsv}>{t('payouts.export')}</Button>{/if}
	{/snippet}
</PageHeader>
<LoadState {loaded} {message} what={t('payouts.title')} onretry={load} />

<SidePanel title={t('payouts.import')} bind:open={importing} dirty={report !== null}>
	<form id="import-form" class="import" onsubmit={importReport}>
		<p class="muted">{t('payouts.importHelp', { currency: session.currency })}</p>
		<Field label={t('payouts.provider')} bind:value={provider} />
		<label>{t('payouts.file')} <input type="file" accept=".csv,text/csv" onchange={pickReport} /></label>
		{#if report?.badLine}<p class="notice danger" role="alert">{t('payouts.badLine', { line: report.badLine })}</p>{/if}
		{#if report?.lines}<p role="status">{t('payouts.read', { n: report.lines.length })}</p>{/if}
		{#if importError}<p class="notice danger" role="alert">{importError}</p>{/if}
	</form>
	{#snippet actions()}
		{#if !report?.lines || !provider.trim()}<small class="muted">{t('payouts.importWhy')}</small>{/if}
		<Button type="submit" form="import-form" disabled={!report?.lines || !provider.trim()}>{t('payouts.importAdd')}</Button>
	{/snippet}
</SidePanel>

<section class="card">
	<div class="row">
		<QuickRanges onpick={(f, t2) => ((from = f), (to = t2))} />
		<div class="dates">
			<Field label={t('payouts.from')} type="date" bind:value={from} />
			<Field label={t('payouts.to')} type="date" bind:value={to} />
		</div>
	</div>
	{#if loaded}
		{#if rows.length === 0}
			<EmptyState title={t('payouts.emptyTitle')} text={t('payouts.none')}>
				{#snippet action()}<Button variant="secondary" onclick={() => (from = daysBack(89))}>{t('payouts.emptyAction')}</Button>{/snippet}
			</EmptyState>
		{:else}
			<DataTable flush labelled label={t('payouts.title')} rows={rows.slice(0, shown)} {columns} rowKey={(r) => r.date + r.provider} />
			<p class="muted">{t('payouts.showing', { n: Math.min(shown, rows.length), total: rows.length })}</p>
			{#if shown < rows.length}<div><Button variant="secondary" onclick={() => (shown += 25)}>{t('payouts.more')}</Button></div>{/if}
			<p class="muted">{t('payouts.takenLine', { taken: fullMoney(taken, currency), refunds: fullMoney(refunded, currency) })}</p>
			{#if noReport}<p class="muted">{t('payouts.noReport', { n: noReport })}</p>{/if}
			{#if late > 0}<p class="late" role="status">{t('payouts.lateLine', { amount: fullMoney(late, currency) })}</p>{/if}
			<p><strong>{t('payouts.total', { amount: fullMoney(total, currency) })}</strong></p>
		{/if}
	{/if}
</section>

{#if loaded && bills.length}
	<section class="card">
		<h2>{t('payouts.billsTitle')}</h2>
		<p class="muted">{t('payouts.billsNote')}</p>
		<DataTable flush labelled label={t('payouts.billsTitle')} rows={bills} columns={billColumns} rowKey={(b) => b.provider + b.reference} />
	</section>
{/if}

<style>
	p {
		margin: 0;
	}
	.card {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
		font: var(--font-body);
	}
	.import {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.dates {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, var(--field-min)));
		gap: var(--gap-related);
	}
	.late {
		color: var(--color-status-danger-fg);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
