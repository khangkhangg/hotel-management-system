<script lang="ts">
	import { engineText } from '#lib/prices/engineText.ts';
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay } from '#lib/booking/dates.ts';
	import { formatMoney, roundMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import type { Suggestion } from '#lib/prices/grid.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Section from '#lib/ui/Section.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { clockTime, safeChanges, type ChannelStatus } from './roles.ts';

	// Revenue's Today: the price changes waiting, the ones inside the owner's limits first, one button to apply them.
	let { today }: { today: string } = $props();
	const SHOW = 3;

	let rows = $state<Suggestion[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let busy = $state(false);
	let why = $state<Suggestion | null>(null); // the row whose reasons are open
	let channel = $state<ChannelStatus | null>(null);

	async function load() {
		try {
			rows = await api.get<Suggestion[]>(`/api/price-suggestions?days=90`);
			channel = await api.get<ChannelStatus>('/api/channel/status').catch(() => null);
			loaded = true;
			message = '';
		} catch (e) {
			message = errorText(e);
		}
	}
	onMount(load);

	const safe = $derived(safeChanges(rows));
	const net = (list: Suggestion[]) => list.reduce((sum, s) => sum + (s.price - s.current), 0);
	const changes = (list: Suggestion[]) => list.map((s) => ({ ratePlanId: s.ratePlanId, date: s.date, price: s.price }));

	async function apply(list: Suggestion[]) {
		busy = true;
		try {
			await api.post('/api/price-suggestions/apply', { changes: changes(list) });
			toasts.show(t('today.rev.applied', { count: list.length }));
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	const columns = [
		{ id: 'what', label: t('today.col.what'), value: (s: Suggestion) => `${s.roomType}, ${formatDay(s.date)}`, priority: 'main' as const },
		{ id: 'now', label: t('today.col.now'), value: (s: Suggestion) => roundMoney(s.current, session.currency), priority: 'detail' as const, align: 'end' as const },
		{ id: 'suggested', label: t('today.col.suggested'), value: (s: Suggestion) => roundMoney(s.price, session.currency), priority: 'detail' as const, align: 'end' as const },
		{ id: 'confidence', label: t('today.col.confidence'), value: (s: Suggestion) => t(`today.rev.confidence.${s.confidence ?? 'low'}`), priority: 'detail' as const },
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
</script>

{#if !loaded}
	<div data-block="loading"><LoadState {loaded} {message} what={t('today.title')} onretry={load} /></div>
{:else}
	<div data-block="prices">
		<Section title={t('today.rev.title', { count: safe.length })} note={t('today.rev.note', { total: rows.length, from: formatDay(today), to: formatDay(addDays(today, 90)) })}>
			{#snippet actions()}
				{#if safe.length}<Button disabled={busy} onclick={() => apply(safe)}>{t('today.rev.applyAll', { count: safe.length })}</Button>{/if}
			{/snippet}
			{#if safe.length === 0}
				<p class="muted">{t('today.rev.none')}</p>
			{:else}
				<DataTable label={t('today.rev.title', { count: safe.length })} rows={safe.slice(0, SHOW)} rowKey={(s) => s.ratePlanId + s.date} {columns}>
					{#snippet cell(s, column)}
						{#if column.id === 'actions'}
							<span class="row-actions"><Button variant="quiet" onclick={() => (why = s)}>{t('today.rev.why')}</Button><Button variant="secondary" disabled={busy} onclick={() => apply([s])}>{t('today.rev.apply')}</Button></span>
						{:else}
							{column.value(s)}
						{/if}
					{/snippet}
				</DataTable>
				{#if safe.length > SHOW}<p class="muted">{t('today.rev.more', { count: safe.length - SHOW, net: formatMoney(net(safe.slice(SHOW)), session.currency) })} <a href="/prices/suggestions">{t('today.rev.open')}</a></p>{/if}
			{/if}
		</Section>
		{#if channel?.state === 'ok' && channel.at}<p class="muted">{t('today.rev.channels', { time: clockTime(channel.at, session.timeZone) })}</p>{:else if channel?.state === 'error'}<p class="muted">{t('today.rev.channelsFailed')} <a href="/setup/sync-log">{t('today.rev.openLog')}</a></p>{/if}
	</div>
{/if}

{#if why}
	<SidePanel title={t('today.rev.whyTitle', { what: `${why.roomType}, ${formatDay(why.date)}` })} open onclose={() => (why = null)}>
		<p>{t('today.rev.whyMove', { now: formatMoney(why.current, session.currency), next: formatMoney(why.price, session.currency) })}</p>
		<ul class="why">
			{#each why.reasons as r}<li>{engineText(r)}</li>{/each}
			<li>{why.competitor === null ? t('today.rev.whyNoComp') : t('today.rev.whyComp', { price: formatMoney(why.competitor, session.currency) })}</li>
			{#if why.floor !== null && why.ceiling !== null}<li>{t('today.rev.whyLimits', { floor: formatMoney(why.floor, session.currency), ceiling: formatMoney(why.ceiling, session.currency) })}</li>{/if}
		</ul>
	</SidePanel>
{/if}

<style>
	.why { margin: 0; padding-inline-start: var(--space-4); display: flex; flex-direction: column; gap: var(--space-2); }
	.muted { color: var(--color-text-muted); margin: 0; }
	.row-actions { display: inline-flex; justify-content: end; }
</style>
