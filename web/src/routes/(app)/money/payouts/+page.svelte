<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import QuickRanges from '#lib/ui/QuickRanges.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	type Row = { date: string; provider: string; currency: string; payments: number; gross: number; refunds: number; net: number };

	const iso = (d: Date) => d.toISOString().slice(0, 10);
	let from = $state(iso(new Date(Date.now() - 29 * 86400000)));
	let to = $state(iso(new Date()));
	let rows = $state<Row[]>([]);
	let loaded = $state(false);
	let message = $state('');

	async function load() {
		message = '';
		shown = 25;
		try {
			rows = await api.get<Row[]>(`/api/payouts?from=${from}&to=${to}`);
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
	// The list pages at 25 rows; the totals always cover every row.
	let shown = $state(25);
	const columns = [
		{ id: 'date', label: t('payouts.date'), value: (r: Row) => r.date, priority: 'main' as const },
		{ id: 'provider', label: t('payouts.provider'), value: (r: Row) => `${r.provider} · ${r.payments === 1 ? t('payments.countOne') : t('payments.count', { n: r.payments })}`, priority: 'detail' as const },
		{ id: 'gross', label: t('payouts.gross'), value: (r: Row) => formatMoney(r.gross, r.currency), priority: 'extra' as const, align: 'end' as const },
		{ id: 'refunds', label: t('payouts.refunds'), value: (r: Row) => formatMoney(r.refunds, r.currency), priority: 'extra' as const, align: 'end' as const },
		{ id: 'net', label: t('payouts.net'), value: (r: Row) => formatMoney(r.net, r.currency), priority: 'status' as const, align: 'end' as const }
	];
	const currency = $derived(rows[0]?.currency ?? 'USD');
</script>

<svelte:head><title>{t('payouts.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('payouts.title')} note={t('payouts.note')} />
<LoadState {loaded} {message} what={t('payouts.title')} onretry={load} />

<section class="card">
	<div class="row">
		<QuickRanges onpick={(f, t2) => ((from = f), (to = t2))} />
		<Field label={t('payouts.from')} type="date" bind:value={from} />
		<Field label={t('payouts.to')} type="date" bind:value={to} />
	</div>
	{#if loaded}
		{#if rows.length === 0}
			<EmptyState title={t('payouts.emptyTitle')} text={t('payouts.none')}>
				{#snippet action()}<Button variant="secondary" onclick={() => (from = iso(new Date(Date.now() - 89 * 86400000)))}>{t('payouts.emptyAction')}</Button>{/snippet}
			</EmptyState>
		{:else}
			<DataTable flush label={t('payouts.title')} rows={rows.slice(0, shown)} {columns} rowKey={(r) => r.date + r.provider} />
			<p class="muted">{t('payouts.showing', { n: Math.min(shown, rows.length), total: rows.length })}</p>
			{#if shown < rows.length}<div><Button variant="secondary" onclick={() => (shown += 25)}>{t('payouts.more')}</Button></div>{/if}
			<p class="muted">{t('payouts.takenLine', { taken: formatMoney(taken, currency), refunds: formatMoney(refunded, currency) })}</p>
			<p><strong>{t('payouts.total', { amount: formatMoney(total, currency) })}</strong></p>
		{/if}
	{/if}
</section>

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
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
