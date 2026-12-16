<script lang="ts">
	import { engineText } from '#lib/prices/engineText.ts';
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay, localDates } from '#lib/booking/dates.ts';
	import { formatMoney, roundMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { fromTo, split, type Sug } from '#lib/prices/suggestions.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Section from '#lib/ui/Section.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { clockTime, type ChannelStatus } from './roles.ts';

	// Revenue's Today: the same queue as Suggestions, the changes inside the owner's limits, one button to apply them.
	let { today }: { today: string } = $props();
	const SHOW = 3;

	let rows = $state<Sug[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let busy = $state(false);
	let failed = $state<Sug[] | null>(null); // the list that did not apply, for the retry
	let why = $state<Sug | null>(null); // the row whose reasons are open
	let channel = $state<ChannelStatus | null>(null);

	async function load() {
		try {
			rows = await api.get<Sug[]>('/api/suggestions');
			channel = await api.get<ChannelStatus>('/api/channel/status').catch(() => null);
			loaded = true;
			message = '';
		} catch (e) {
			message = errorText(e);
		}
	}
	onMount(load);

	const safe = $derived(split(rows).safe);
	const now = (s: Sug) => fromTo(s.change).from ?? 0;
	const next = (s: Sug) => fromTo(s.change).to ?? 0;
	const net = (list: Sug[]) => list.reduce((sum, s) => sum + next(s) - now(s), 0);

	async function apply(list: Sug[]) {
		busy = true;
		failed = null;
		message = '';
		try {
			const r = await api.post<{ approved: string[]; left: string[] }>('/api/suggestions/approve-safe', { ids: list.map((s) => s.id) });
			toasts.show(r.left.length ? t('pe.appliedSomeLeft', { n: r.approved.length, left: r.left.length }) : t('today.rev.applied', { count: r.approved.length }));
			await load();
		} catch (e) {
			message = errorText(e);
			failed = list;
		} finally {
			busy = false;
		}
	}

	const columns = [
		{ id: 'what', label: t('today.col.what'), value: (s: Sug) => localDates(s.title), priority: 'main' as const },
		{ id: 'now', label: t('today.col.now'), value: (s: Sug) => roundMoney(now(s), session.currency), priority: 'detail' as const, align: 'end' as const },
		{ id: 'suggested', label: t('today.col.suggested'), value: (s: Sug) => roundMoney(next(s), session.currency), priority: 'detail' as const, align: 'end' as const },
		{ id: 'confidence', label: t('today.col.confidence'), value: (s: Sug) => t(`today.rev.confidence.${s.confidence}`), priority: 'detail' as const },
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
</script>

{#if !loaded}
	<div data-block="loading"><LoadState {loaded} {message} what={t('today.title')} onretry={load} /></div>
{:else}
	<div data-block="prices">
		{#if failed}
			<p class="muted" role="alert">{message} <Button variant="secondary" disabled={busy} onclick={() => apply(failed!)}>{t('common.retry')}</Button></p>
		{/if}
		<Section title={t('today.rev.title', { count: safe.length })} note={t('today.rev.note', { total: rows.length, from: formatDay(today), to: formatDay(addDays(today, 29)) })}>
			{#snippet actions()}
				{#if safe.length}<Button disabled={busy} onclick={() => apply(safe)}>{t('today.rev.applyAll', { count: safe.length })}</Button>{/if}
			{/snippet}
			{#if safe.length === 0}
				<p class="muted">{t('today.rev.none')}</p>
			{:else}
				<DataTable label={t('today.rev.title', { count: safe.length })} rows={safe.slice(0, SHOW)} rowKey={(s) => s.id} {columns} labelled>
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
	<SidePanel title={t('today.rev.whyTitle', { what: localDates(why.title) })} open onclose={() => (why = null)}>
		<p>{t('today.rev.whyMove', { now: formatMoney(now(why), session.currency), next: formatMoney(next(why), session.currency) })}</p>
		<ul class="why">
			{#each why.reason as r (r.label + r.value)}<li>{engineText(r.label)}: {engineText(r.value)}{#if r.note} ({engineText(r.note)}){/if}</li>{/each}
		</ul>
	</SidePanel>
{/if}

<style>
	.why { margin: 0; padding-inline-start: var(--space-4); display: flex; flex-direction: column; gap: var(--space-2); }
	.muted { color: var(--color-text-muted); margin: 0; }
	.row-actions { display: inline-flex; justify-content: end; }
</style>
