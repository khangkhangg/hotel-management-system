<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay, rangeDays } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { nightlyOccupancy } from '#lib/booking/occupancy.ts';
	import type { CalendarData } from '#lib/booking/types.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import type { Suggestion } from '#lib/prices/grid.ts';
	import type { Item, Now } from '#lib/team/team.ts';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import NeedsYou from './NeedsYou.svelte';
	import NightBars from './NightBars.svelte';
	import { buildToday } from './today.ts';
	import { channelRow, ownerView, safeChanges, type ChannelStatus } from './roles.ts';
	import WorkingToday from './WorkingToday.svelte';

	// The owner decides and is informed (docs/personas.md): decisions first, the desk as one line, the next 14 nights, who works.
	// A refund and a price change open in a panel here, so the owner decides without leaving Today.
	let { today }: { today: string } = $props();

	let now = $state<Now | null>(null);
	let channel = $state<ChannelStatus | null>(null);
	let calendar = $state<CalendarData>({ rooms: [], stays: [] });
	let suggestions = $state<Suggestion[]>([]);
	type Month = { now: { revenue: number }; before?: { revenue: number } };
	let taken = $state<number | null>(null);
	let month = $state<Month | null>(null);
	let lastYear = $state<CalendarData>({ rooms: [], stays: [] });
	// 52 weeks back, so each night is compared with the same weekday.
	const yearAgo = $derived(addDays(today, -364));
	let loaded = $state(false);
	let message = $state('');
	let panel = $state<{ kind: 'refund'; item: Item } | { kind: 'price'; s: Suggestion } | null>(null);
	let busy = $state(false);

	async function load() {
		try {
			[now, calendar] = await Promise.all([api.get<Now>('/api/team/now'), api.get<CalendarData>(`/api/calendar?from=${addDays(today, -1)}&to=${addDays(today, 14)}`)]);
			channel = await api.get<ChannelStatus>('/api/channel/status').catch(() => null);
			// Money and last year are extras: without them the other tiles still show.
			[taken, month, lastYear] = await Promise.all([
				api.get<{ total: number }>('/api/end-of-day').then((d) => d.total, () => null),
				api.get<Month>('/api/reports/summary?period=month&compare=year').catch(() => null),
				api.get<CalendarData>(`/api/calendar?from=${yearAgo}&to=${addDays(yearAgo, 14)}`).catch(() => ({ rooms: [], stays: [] }))
			]);
			suggestions = await api.get<Suggestion[]>('/api/price-suggestions?days=30').catch(() => []);
			loaded = true;
			message = '';
		} catch (e) {
			message = errorText(e);
		}
	}

	onMount(() => {
		void session.activeProperty;
		load();
	});

	const view = $derived(ownerView(now?.groups.flatMap((g) => g.items) ?? []));
	// A price change the one-tap rule leaves out (it moves the price more than 15 percent) is the owner's to decide.
	const exceptions = $derived(suggestions.filter((s) => !safeChanges([s]).length));
	const exceptionItems = $derived<Item[]>(
		exceptions.map((s) => ({ kind: 'price_exception', id: `${s.ratePlanId}|${s.date}`, subject: `${s.roomType}, ${formatDay(s.date)}`, role: 'owner', waitingMinutes: 0, pastTarget: false, money: null, owner: null, suggested: null }))
	);
	const needs = $derived([...view.needs, ...(channelRow(channel) ? [channelRow(channel)!] : []), ...exceptionItems]);
	const nights = $derived(nightlyOccupancy(calendar.stays, calendar.rooms.length, rangeDays(today, 14)));
	const tonight = $derived(nights[0]);
	const lastNight = $derived(nightlyOccupancy(calendar.stays, calendar.rooms.length, [addDays(today, -1)])[0]);
	const lastYearNights = $derived(nightlyOccupancy(lastYear.stays, lastYear.rooms.length, rangeDays(yearAgo, 14)));
	const arriving = $derived(calendar.stays.filter((s) => s.from === today && ['confirmed', 'pending', 'checked_in'].includes(s.status)));
	const arrived = $derived(arriving.filter((s) => s.status === 'checked_in').length);
	const toCollect = $derived(buildToday(calendar, [], today, new Date()).collect.amount);
	const monthName = $derived(new Date(`${today}T00:00:00Z`).toLocaleDateString('en', { month: 'long', timeZone: 'UTC' }));
	const change = $derived(month?.before?.revenue ? Math.round((month.now.revenue / month.before.revenue - 1) * 100) : null);

	function pick(i: Item) {
		if (i.kind === 'refund') panel = { kind: 'refund', item: i };
		else if (i.kind === 'price_exception') {
			const s = exceptions.find((x) => `${x.ratePlanId}|${x.date}` === i.id);
			if (!s) return false;
			panel = { kind: 'price', s };
		} else return false;
		return true;
	}

	async function decide(action: 'approve' | 'reject') {
		if (panel?.kind !== 'refund') return;
		busy = true;
		try {
			await api.post(`/api/refunds/${panel.item.id}/${action}`, {});
			toasts.show(t(action === 'approve' ? 'today.refundApproved' : 'today.refundRejected'));
			panel = null;
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	async function apply() {
		if (panel?.kind !== 'price') return;
		const { s } = panel;
		busy = true;
		try {
			await api.post('/api/price-suggestions/apply', { changes: [{ ratePlanId: s.ratePlanId, date: s.date, price: s.price }] });
			toasts.show(t('today.rev.applied', { count: 1 }));
			panel = null;
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}
</script>

{#if !loaded}
	<div data-block="loading"><LoadState {loaded} {message} what={t('today.title')} onretry={load} /></div>
{:else if now}
	{#if calendar.rooms.length === 0}
		<EmptyState title={t('today.setupTitle')} text={t('today.setupText')}>
			{#snippet action()}<Button href="/setup">{t('today.setupAction')}</Button>{/snippet}
		</EmptyState>
	{/if}
	<NeedsYou items={needs} onpick={pick} />
	{#if view.desk.waiting > 0}
		<p class="line">{t('today.deskLine', { waiting: view.desk.waiting, late: view.desk.pastTarget })} <a href="/team">{t('today.openTeam')}</a></p>
	{/if}
	<ul class="tiles" aria-label={t('today.tilesLabel')}>
		{#if taken !== null}
			<li><span class="muted">{t('today.takenTile')}</span><strong>{formatMoney(taken, session.currency)}</strong><span class="muted">{t('today.toCollect', { amount: formatMoney(toCollect, session.currency) })}</span></li>
		{/if}
		<li><span class="muted">{t('today.tonight')}</span><strong>{t('today.nightCount', { booked: tonight?.booked ?? 0, total: tonight?.total ?? 0 })}</strong><span class="muted">{t('today.tonightNote', { percent: tonight?.percent ?? 0, booked: lastNight.booked, total: lastNight.total })}</span></li>
		<li><span class="muted">{t('today.arrivalsTile')}</span><strong>{t('today.nightCount', { booked: arrived, total: arriving.length })}</strong></li>
		{#if month}
			<li><span class="muted">{t('today.monthTile', { month: monthName })}</span><strong>{formatMoney(month.now.revenue, session.currency)}</strong>
				{#if change !== null}<span class="muted">{t('today.onLastYear', { percent: change > 0 ? `+${change}` : change })}</span>{/if}</li>
		{/if}
	</ul>
	<NightBars {nights} lastYear={lastYearNights} title={t('today.next14')} />
	<WorkingToday {now} />
{/if}

{#if panel?.kind === 'refund'}
	<SidePanel title={t('today.refundTitle', { guest: panel.item.subject })} open onclose={() => (panel = null)}>
		<dl class="facts">
			<dt>{t('panel.amount')}</dt><dd>{formatMoney(panel.item.money ?? 0, session.currency)}</dd>
			<dt>{t('payments.reason')}</dt><dd>{(panel.item as Item & { detail?: string }).detail}</dd>
		</dl>
		{#snippet actions()}
			<Button variant="secondary" disabled={busy} onclick={() => decide('reject')}>{t('payments.reject')}</Button>
			<Button disabled={busy} onclick={() => decide('approve')}>{t('payments.approve')}</Button>
		{/snippet}
	</SidePanel>
{:else if panel?.kind === 'price'}
	{@const price = panel.s.price}
	<SidePanel title={t('today.priceTitle', { what: panel.s.roomType })} open onclose={() => (panel = null)}>
		<p>{t('today.rev.whyMove', { now: formatMoney(panel.s.current, session.currency), next: formatMoney(panel.s.price, session.currency) })}</p>
		<ul class="facts">
			{#each panel.s.reasons as r}<li>{r}</li>{/each}
			{#if panel.s.floor !== null && panel.s.ceiling !== null}
				<li>{t('today.rev.whyLimits', { floor: formatMoney(panel.s.floor, session.currency), ceiling: formatMoney(panel.s.ceiling, session.currency) })}</li>
			{/if}
		</ul>
		{#snippet actions()}
			<Button disabled={busy} onclick={apply}>{t('today.priceApply', { price: formatMoney(price, session.currency) })}</Button>
		{/snippet}
	</SidePanel>
{/if}

<style>
	.line { margin: 0; }
	.muted { color: var(--color-text-muted); font: var(--font-caption); }
	.tiles { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--gap-related, var(--space-3)); }
	.tiles li { display: flex; flex-direction: column; gap: var(--space-1); padding: var(--space-4); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-card); background: var(--color-surface); }
	.tiles strong { font: var(--font-title); }
	.facts { margin: 0; padding: 0; list-style: none; display: grid; gap: var(--space-2); }
	dl.facts { grid-template-columns: auto 1fr; }
	dd { margin: 0; }
</style>
