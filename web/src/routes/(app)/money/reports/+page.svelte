<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Section from '#lib/ui/Section.svelte';
	import QuickRanges from '#lib/ui/QuickRanges.svelte';
	import StatTile from '#lib/ui/StatTile.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let from = $state(addDays(session.today, -30));
	let to = $state(session.today);
	let message = $state('');
	let done = $state('');
	let busy = $state(false);

	type Period = { from: string; to: string; occupancy: number; adr: number; revpar: number };
	type Night = { date: string; booked: number; pickup: number; pickupBefore: number };
	type Weekly = { currency: string; thisWeek: Period; lastWeek: Period; nights: Night[]; pickup: number; pickupBefore: number };
	let weekly = $state<Weekly | null>(null);
	let weeklyMessage = $state('');

	async function loadWeekly() {
		weeklyMessage = '';
		try {
			weekly = await api.get<Weekly>('/api/reports/weekly');
		} catch (e) {
			weeklyMessage = errorText(e);
		}
	}
	$effect(() => {
		void loadWeekly();
	});

	const nightColumns = [
		{ id: 'date', label: t('reports.night'), value: (n: Night) => formatDay(n.date), priority: 'main' as const },
		{ id: 'booked', label: t('reports.booked'), value: (n: Night) => t('reports.bookedN', { n: n.booked }), align: 'end' as const },
		{ id: 'pickup', label: t('reports.pickedUp'), value: (n: Night) => t('reports.pickedUpN', { n: n.pickup }), align: 'end' as const },
		{ id: 'before', label: t('reports.pickedUpBefore'), value: (n: Night) => t('reports.pickedUpBeforeN', { n: n.pickupBefore }), align: 'end' as const }
	];

	async function save(url: string, name: string) {
		message = done = '';
		busy = true;
		try {
			const csv = await api.get<string>(url);
			const link = document.createElement('a');
			link.href = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
			link.download = name;
			link.click();
			URL.revokeObjectURL(link.href);
			done = t('reports.downloaded');
		} catch (e) {
			message = errorText(e);
		}
		busy = false;
	}

	function download(event: SubmitEvent) {
		event.preventDefault();
		void save(`/api/reports/reservations.csv?from=${from}&to=${to}`, `reservations-${from}-to-${to}.csv`);
	}
</script>

<svelte:head><title>{t('reports.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('reports.title')} note={t('reports.note')} />
{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
{#if done}<p class="notice success" role="status">{done}</p>{/if}

<section class="stack" aria-label={t('reports.weekly')}>
	<LoadState loaded={!!weekly} message={weeklyMessage} what={t('reports.weeklyWhat')} onretry={loadWeekly} />
	{#if weekly}
		{@const w = weekly}
		{@const money = (n: number) => formatMoney(n, w.currency)}
		<Section title={t('reports.weekly')} note={t('reports.weeklyNote', { from: formatDay(w.thisWeek.from), to: formatDay(addDays(w.thisWeek.to, -1)) })}>
			<div class="tiles" data-four="true">
				<StatTile label={t('reports.occupancy')} value={`${w.thisWeek.occupancy.toFixed(1)}%`} note={t('reports.lastWeek', { value: `${w.lastWeek.occupancy.toFixed(1)}%` })} />
				<StatTile label={t('reports.adr')} value={money(w.thisWeek.adr)} note={t('reports.lastWeek', { value: money(w.lastWeek.adr) })} />
				<StatTile label={t('reports.revpar')} value={money(w.thisWeek.revpar)} note={t('reports.lastWeek', { value: money(w.lastWeek.revpar) })} />
				<StatTile label={t('reports.pickup')} value={String(w.pickup)} note={t('reports.lastWeek', { value: String(w.pickupBefore) })} />
			</div>
			<DataTable flush label={t('reports.nights')} rows={w.nights} columns={nightColumns} rowKey={(n) => n.date}>{#snippet cell(n, column)}{#if column.id === 'date'}{column.value(n)}{:else}{@const [num, ...rest] = column.value(n).split(' ')}<span>{num}</span><span class="mean"> {rest.join(' ')}</span>{/if}{/snippet}</DataTable>
			<div><Button variant="secondary" disabled={busy} onclick={() => save('/api/reports/weekly.csv', `weekly-numbers-${w.thisWeek.to}.csv`)}>{t('reports.downloadWeekly')}</Button></div>
		</Section>
	{/if}
</section>

<Section title={t('reports.reservations')} note={t('reports.reservationsNote')}>
	<form class="stack" onsubmit={download}>
		<QuickRanges onpick={(f, t2) => ((from = f), (to = t2))} />
		<FormGrid>
			<Field label={t('reports.from')} type="date" bind:value={from} />
			<Field label={t('reports.to')} type="date" bind:value={to} />
		</FormGrid>
		<div><Button type="submit" disabled={busy || !from || !to || to < from}>{t('reports.download')}</Button></div>
	</form>
</Section>

<style>
	/* The column heading says what the number is; the phone has no heading row, so the words stay there. */
	.mean {
		display: none;
	}
	@media (width < 640px) {
		.mean {
			display: inline;
		}
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--field-min), 1fr));
		gap: var(--gap-group);
	}
	/* four tiles split two and two when the row cannot hold all four, never three and one */
	@media (width < 1024px) {
		.tiles[data-four='true'] {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
